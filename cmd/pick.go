package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/fatih/color"
	"github.com/nickhudkins/tk2/model"
	"github.com/nickhudkins/tk2/render"
	"github.com/spf13/cobra"
)

var (
	pickProj string
	pickCat  string
)

var pickCmd = &cobra.Command{
	Use:         "pick",
	Short:       "Interactive fzf picker with inline actions (triage workhorse)",
	Aliases:     []string{"i"},
	Annotations: map[string]string{"group": "Interactive:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		base := func(t *model.Task) bool {
			if !model.VisibleByDefault(t.Status) {
				return false
			}
			if pickProj != "" && t.Project != pickProj {
				return false
			}
			if pickCat != "" && t.Category != pickCat {
				return false
			}
			return true
		}
		return runPicker(base)
	},
}

var pickStatusFilters = []string{"", model.StatusTodo, model.StatusNext, model.StatusNow}
var pickStatusLabels = []string{"all", "todo", "next", "now"}

// runPicker loops: show fzf, apply the chosen action, reload, repeat. Esc exits.
func runPicker(base func(*model.Task) bool) error {
	if err := requireFzf(); err != nil {
		return err
	}
	if all, _ := st.List(base); len(all) == 0 {
		fmt.Println("No tasks.")
		return nil
	}

	filterIdx := 0
	for {
		idx := filterIdx
		eff := func(t *model.Task) bool {
			if base != nil && !base(t) {
				return false
			}
			if pickStatusFilters[idx] != "" {
				return t.Status == pickStatusFilters[idx]
			}
			return true
		}
		tasks, _ := st.List(eff)

		var b strings.Builder
		for _, t := range tasks {
			fmt.Fprintf(&b, "%s\t%s\t%s\n", t.ID, t.Path, render.TaskLine(t, renderOpts(true)))
		}

		label := color.New(color.FgYellow, color.Bold).Sprintf("[status:%s]", pickStatusLabels[idx])
		header := label + "  enter:edit  ^e:status  ^n:now  ^a:archive  ^l:category  ^p:project\n" +
			"^t:tag  ^x:delete  ^f:filter  tab:multi  esc:quit"

		fzf := exec.Command("fzf",
			"--ansi", "--multi", "--no-sort", "--reverse", "--height", "90%",
			"--with-nth", "3..", "--delimiter", "\t",
			"--header", header, "--header-first",
			"--expect", "ctrl-e,ctrl-n,ctrl-a,ctrl-l,ctrl-p,ctrl-t,ctrl-x,ctrl-f",
			"--preview", "cat {2}", "--preview-window", "right:50%:wrap",
		)
		fzf.Stdin = strings.NewReader(strings.TrimRight(b.String(), "\n"))
		fzf.Stderr = os.Stderr
		out, _ := fzf.Output()
		output := strings.TrimRight(string(out), "\n")
		if output == "" {
			return nil
		}

		lines := strings.Split(output, "\n")
		action := lines[0]
		if action == "ctrl-f" {
			filterIdx = (filterIdx + 1) % len(pickStatusFilters)
			continue
		}

		var ids []string
		for _, l := range lines[1:] {
			if f := strings.SplitN(l, "\t", 2); len(f) >= 1 && f[0] != "" {
				ids = append(ids, f[0])
			}
		}
		sel := resolveMany(ids)
		if len(sel) == 0 {
			continue
		}

		switch action {
		case "": // enter
			if len(sel) == 1 {
				_ = editFile(sel[0].Path)
			} else {
				for _, t := range sel {
					fmt.Printf("%s  %s\n", t.ID, t.Title)
				}
			}
		case "ctrl-e":
			pickSetStatus(sel)
		case "ctrl-n":
			pickBatch(sel, func(t *model.Task) error { return st.SetStatus(t, model.StatusNow) }, "now")
		case "ctrl-a":
			pickBatch(sel, func(t *model.Task) error { return st.Archive(t) }, "archived")
		case "ctrl-x":
			pickDelete(sel)
		case "ctrl-l":
			pickMoveCategory(sel)
		case "ctrl-p":
			pickMoveProject(sel)
		case "ctrl-t":
			pickTag(sel)
		}
		fmt.Println()
	}
}

func resolveMany(ids []string) []*model.Task {
	var out []*model.Task
	for _, id := range ids {
		if t, err := st.Resolve(id); err == nil {
			out = append(out, t)
		}
	}
	return out
}

func pickBatch(tasks []*model.Task, fn func(*model.Task) error, label string) {
	for _, t := range tasks {
		id, title := t.ID, t.Title
		if err := fn(t); err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", id, err)
			continue
		}
		fmt.Printf("%s %s: %s\n", label, id, title)
	}
}

func pickSetStatus(tasks []*model.Task) {
	status, ok := selectStatus()
	if !ok {
		return
	}
	pickBatch(tasks, func(t *model.Task) error { return st.SetStatus(t, status) }, status)
}

func pickDelete(tasks []*model.Task) {
	for _, t := range tasks {
		id, title := t.ID, t.Title
		if err := st.Delete(t); err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", id, err)
			continue
		}
		fmt.Printf("deleted %s: %s\n", id, title)
	}
}

func pickMoveCategory(tasks []*model.Task) {
	cat, ok := selectCategory(true)
	if !ok {
		return
	}
	dest := st.CategoryDir(cat)
	for _, t := range tasks {
		if err := st.Move(t, dest); err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", t.ID, err)
			continue
		}
		fmt.Printf("%s → ‹%s›\n", t.ID, cat)
	}
}

func pickMoveProject(tasks []*model.Task) {
	p, ok := selectProject()
	if !ok {
		return
	}
	for _, t := range tasks {
		if err := st.Move(t, p.Path); err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", t.ID, err)
			continue
		}
		fmt.Printf("%s → ‹%s/%s›\n", t.ID, p.Category, p.Slug)
	}
}

func pickTag(tasks []*model.Task) {
	all, _ := st.List(nil)
	seen := map[string]bool{}
	var tags []string
	for _, t := range all {
		for _, tag := range t.Tags {
			if !seen[tag] {
				seen[tag] = true
				tags = append(tags, tag)
			}
		}
	}
	sel, ok := fzfSelect(strings.Join(tags, "\n"), false, "--print-query", "--header", "tag — type a new one")
	if !ok {
		return
	}
	tag := sel[0]
	if len(sel) >= 2 && sel[1] != "" {
		tag = sel[1]
	}
	tag = strings.TrimSpace(strings.TrimPrefix(tag, "#"))
	if tag == "" {
		return
	}
	for _, t := range tasks {
		has := false
		for _, e := range t.Tags {
			if e == tag {
				has = true
				break
			}
		}
		if has {
			continue
		}
		t.Tags = append(t.Tags, tag)
		if err := st.Save(t); err == nil {
			fmt.Printf("%s +#%s\n", t.ID, tag)
		}
	}
}

func init() {
	pickCmd.Flags().StringVar(&pickProj, "proj", "", "Scope to a project slug")
	pickCmd.Flags().StringVar(&pickCat, "cat", "", "Scope to a category")
	rootCmd.AddCommand(pickCmd)
}
