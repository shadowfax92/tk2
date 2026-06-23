package cmd

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/nickhudkins/tk2/config"
	"github.com/nickhudkins/tk2/model"
	"github.com/nickhudkins/tk2/render"
	"github.com/nickhudkins/tk2/store"
)

// dashboard is the bare `tk` view: focus banner, goals, due-soon, active
// projects, now, next, counts, and configured widgets — all focus-scoped.
func dashboard() error {
	focus := st.ReadFocus()
	inScope := func(t *model.Task) bool {
		return focus == nil || focus.Matches(t.Category, t.Project)
	}

	bold := color.New(color.Bold)
	dim := color.New(color.Faint)

	if focus != nil {
		color.New(color.FgHiMagenta, color.Bold).Printf("🎯 Focus: %s", focus.Label())
		if rem := focus.Remaining(); rem > 0 {
			dim.Printf("   (%s left)", humanDur(rem))
		}
		fmt.Print("\n\n")
	}

	if goals, _ := st.ReadGoals(); len(goals) > 0 {
		color.New(color.FgGreen, color.Bold).Println("🏁 Goals")
		render.Goals(goals)
		fmt.Println()
	}

	dueTasks, _ := st.List(func(t *model.Task) bool {
		return inScope(t) && model.VisibleByDefault(t.Status) && t.HasDue() && t.DaysUntilDue() <= cfg.Dashboard.DueSoonDays
	})
	if len(dueTasks) > 0 {
		sort.SliceStable(dueTasks, func(i, j int) bool { return dueTasks[i].DaysUntilDue() < dueTasks[j].DaysUntilDue() })
		color.New(color.FgYellow, color.Bold).Println("⏰ Due Soon")
		for i, t := range dueTasks {
			fmt.Printf("  %d. %s\n", i+1, render.TaskLine(t, renderOpts(true)))
		}
		fmt.Println()
	}

	projs, _ := st.Projects()
	var active []model.Project
	for _, p := range projs {
		if p.Status == model.ProjectStatusNext && (focus == nil || focus.Matches(p.Category, p.Slug)) {
			active = append(active, p)
		}
	}
	if len(active) > 0 {
		color.New(color.FgMagenta, color.Bold).Println("📋 Active Projects")
		for _, p := range active {
			now, next, todo := st.ProjectTaskCounts(p.Slug)
			fmt.Printf("  %-18s %s  %s\n", bold.Sprint(p.Slug), p.Title,
				dim.Sprintf("(%d now, %d next, %d todo)", now, next, todo))
		}
		fmt.Println()
	}

	nowTasks, _ := st.List(func(t *model.Task) bool { return inScope(t) && t.Status == model.StatusNow })
	if cfg.Dashboard.MaxNow > 0 {
		bold.Printf("🔥 Now [%d/%d] (%s)\n", len(nowTasks), cfg.Dashboard.MaxNow, time.Now().Format("Mon Jan 2"))
	} else {
		bold.Printf("🔥 Now (%s)\n", time.Now().Format("Mon Jan 2"))
	}
	if len(nowTasks) == 0 {
		dim.Println("  Nothing in now. `tk plan` to pull from todo/next.")
	} else {
		for i, t := range nowTasks {
			fmt.Printf("  %d. %s\n", i+1, render.TaskLine(t, renderOpts(true)))
		}
	}
	fmt.Println()

	nextTasks, _ := st.List(func(t *model.Task) bool { return inScope(t) && t.Status == model.StatusNext })
	if len(nextTasks) > 0 {
		c := color.New(color.FgCyan, color.Bold)
		if cfg.Dashboard.MaxNext > 0 {
			c.Printf("🔜 Next [%d/%d]\n", len(nextTasks), cfg.Dashboard.MaxNext)
		} else {
			c.Println("🔜 Next")
		}
		for i, t := range nextTasks {
			fmt.Printf("  %d. %s\n", i+1, render.TaskLine(t, renderOpts(true)))
		}
		fmt.Println()
	}

	all, _ := st.List(func(t *model.Task) bool {
		return inScope(t) && model.VisibleByDefault(t.Status)
	})
	counts := map[string]int{}
	inbox := 0
	for _, t := range all {
		counts[t.Status]++
		if t.Category == store.InboxDir {
			inbox++
		}
	}
	dim.Printf("Inbox: %d  Todo: %d  Next: %d  Now: %d\n",
		inbox, counts[model.StatusTodo], counts[model.StatusNext], counts[model.StatusNow])

	for _, w := range cfg.Widgets {
		renderWidget(w)
	}
	return nil
}

func renderWidget(w config.Widget) {
	files := mdFiles(w.Path)
	if len(files) == 0 {
		return
	}
	rand.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
	n := w.Pick
	if n <= 0 || n > len(files) {
		n = len(files)
	}
	fmt.Println()
	color.New(color.FgBlue, color.Bold).Printf("📝 %s\n", w.Title)
	for _, f := range files[:n] {
		fmt.Printf("  %s\n", render.FileTitle(f))
	}
}

func mdFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files
}

func humanDur(d time.Duration) string {
	d = d.Round(time.Minute)
	h := d / time.Hour
	m := (d % time.Hour) / time.Minute
	if h > 0 {
		return fmt.Sprintf("%dh%02dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}
