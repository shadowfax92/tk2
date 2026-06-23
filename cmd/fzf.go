package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/nickhudkins/tk2/model"
	"github.com/nickhudkins/tk2/render"
	"github.com/nickhudkins/tk2/store"
)

func hasFzf() bool {
	_, err := exec.LookPath("fzf")
	return err == nil
}

func requireFzf() error {
	if !hasFzf() {
		return fmt.Errorf("fzf is required for interactive selection. Install: brew install fzf")
	}
	return nil
}

// fzfSelect pipes input into fzf and returns selected lines. ok is false on
// cancel (esc/ctrl-c) or empty selection.
func fzfSelect(input string, multi bool, extraArgs ...string) (lines []string, ok bool) {
	if !hasFzf() {
		return nil, false
	}
	args := []string{"--ansi", "--height", "60%", "--reverse"}
	if multi {
		args = append(args, "--multi")
	}
	args = append(args, extraArgs...)
	fzf := exec.Command("fzf", args...)
	fzf.Stdin = strings.NewReader(input)
	fzf.Stderr = os.Stderr
	out, _ := fzf.Output()
	txt := strings.TrimRight(string(out), "\n")
	if txt == "" {
		return nil, false
	}
	return strings.Split(txt, "\n"), true
}

// resolveArgs turns id arguments into tasks, reporting any that don't resolve.
func resolveArgs(args []string) []*model.Task {
	var tasks []*model.Task
	for _, a := range args {
		id := strings.TrimSpace(a)
		t, err := st.Resolve(id)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skip %q: %v\n", id, err)
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks
}

func pickTasks(prompt string, filter func(*model.Task) bool) []*model.Task {
	return pickTasksWithBacklog(prompt, filter, false)
}

// pickTasksWithBacklog keeps parked tasks hidden except for the dedicated backlog flow.
func pickTasksWithBacklog(prompt string, filter func(*model.Task) bool, includeBacklog bool) []*model.Task {
	tasks, _ := st.List(taskPickerFilter(filter, includeBacklog))
	if len(tasks) == 0 {
		fmt.Fprintln(os.Stderr, "No matching tasks.")
		return nil
	}
	var b strings.Builder
	for _, t := range tasks {
		fmt.Fprintf(&b, "%s\t%s\t%s\n", t.ID, t.Path, render.TaskLine(t, renderOpts(true)))
	}
	lines, ok := fzfSelect(strings.TrimRight(b.String(), "\n"), true,
		"--with-nth", "3..", "--delimiter", "\t",
		"--header", prompt, "--preview", "cat {2}", "--preview-window", "right:50%:wrap")
	if !ok {
		return nil
	}
	byID := map[string]*model.Task{}
	for _, t := range tasks {
		byID[t.ID] = t
	}
	var out []*model.Task
	for _, l := range lines {
		id := strings.SplitN(l, "\t", 2)[0]
		if t := byID[id]; t != nil {
			out = append(out, t)
		}
	}
	return out
}

func taskPickerFilter(filter func(*model.Task) bool, includeBacklog bool) func(*model.Task) bool {
	return func(t *model.Task) bool {
		if !includeBacklog && !model.VisibleByDefault(t.Status) {
			return false
		}
		return filter == nil || filter(t)
	}
}

// selectCategory fzf-picks a category; typing a new name creates it. Returns the
// (possibly new) category slug.
func selectCategory(includeInbox bool) (string, bool) {
	cats, _ := st.Categories()
	var items []string
	if includeInbox {
		items = append(items, store.InboxDir)
	}
	items = append(items, cats...)
	lines, ok := fzfSelect(strings.Join(items, "\n"), false,
		"--print-query", "--header", "category — type a new name to create one")
	if !ok {
		return "", false
	}
	sel := lines[0]
	if len(lines) >= 2 && lines[1] != "" {
		sel = lines[1]
	}
	sel = strings.TrimSpace(sel)
	if sel == "" {
		return "", false
	}
	if sel == store.InboxDir {
		return store.InboxDir, true
	}
	slug, err := st.EnsureCategory(sel)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return "", false
	}
	return slug, true
}

// selectProject fzf-picks an active project.
func selectProject() (*model.Project, bool) {
	projs, _ := st.Projects()
	var lines []string
	for _, p := range projs {
		if p.IsActive() {
			lines = append(lines, fmt.Sprintf("%s\t%s ‹%s› [%s]", p.Slug, p.Title, p.Category, p.Status))
		}
	}
	if len(lines) == 0 {
		fmt.Fprintln(os.Stderr, "No projects yet. Create one with `tk proj new \"Title\"`.")
		return nil, false
	}
	sel, ok := fzfSelect(strings.Join(lines, "\n"), false,
		"--with-nth", "2..", "--delimiter", "\t", "--header", "project")
	if !ok {
		return nil, false
	}
	slug := strings.SplitN(sel[0], "\t", 2)[0]
	p, err := st.GetProject(slug)
	if err != nil {
		return nil, false
	}
	return p, true
}

func selectStatus() (string, bool) {
	return selectStatusFrom(model.StatusChoices, "set status")
}

func selectBacklogTarget() (string, bool) {
	return selectStatusFrom(model.BacklogTargetStatuses, "move backlog to")
}

func selectStatusFrom(statuses []string, header string) (string, bool) {
	sel, ok := fzfSelect(strings.Join(statuses, "\n"), false, "--header", header)
	if !ok {
		return "", false
	}
	return strings.TrimSpace(sel[0]), true
}

// editFile opens a path in the configured editor.
func editFile(path string) error {
	c := exec.Command(cfg.Editor, path)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

func parseDue(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if n, err := strconv.Atoi(raw); err == nil {
		return time.Now().AddDate(0, 0, n).Format("2006-01-02"), nil
	}
	if _, err := time.Parse("2006-01-02", raw); err == nil {
		return raw, nil
	}
	return "", fmt.Errorf("invalid --due %q (use a number of days or YYYY-MM-DD)", raw)
}

func normalizeTags(inputs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, in := range inputs {
		for _, p := range strings.FieldsFunc(in, func(r rune) bool { return r == ',' || r == ' ' }) {
			tag := strings.TrimSpace(strings.TrimPrefix(p, "#"))
			if tag != "" && !seen[tag] {
				seen[tag] = true
				out = append(out, tag)
			}
		}
	}
	return out
}
