package render

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/fatih/color"
	"github.com/nickhudkins/tk2/model"
)

var (
	doneColor = color.New(color.FgGreen, color.CrossedOut)
	staleWarn = color.New(color.FgYellow, color.Faint)
	staleCrit = color.New(color.FgRed, color.Faint)
	dimColor  = color.New(color.Faint)
	boldColor = color.New(color.Bold)
	cyanColor = color.New(color.FgCyan)
	nowColor  = color.New(color.FgGreen, color.Bold)
	tagColor  = color.New(color.FgCyan, color.Faint)
	locColor  = color.New(color.FgMagenta, color.Faint)
)

// Opts controls how a task line is rendered.
type Opts struct {
	StaleWarnDays int
	StaleCritDays int
	DueSoonDays   int
	ShowLocation  bool
}

func statusColor(status string) *color.Color {
	switch status {
	case model.StatusTodo:
		return color.New(color.FgWhite)
	case model.StatusNext:
		return cyanColor
	case model.StatusNow:
		return nowColor
	case model.StatusBacklog:
		return dimColor
	}
	return color.New(color.Reset)
}

var (
	dueWarn   = color.New(color.FgYellow)
	dueUrgent = color.New(color.FgRed, color.Bold)
)

func dueColor(daysLeft, dueSoonDays int) *color.Color {
	switch {
	case daysLeft <= 1:
		return dueUrgent
	case daysLeft <= dueSoonDays:
		return dueWarn
	default:
		return dimColor
	}
}

func DueCountdown(daysLeft int, c *color.Color) string {
	switch {
	case daysLeft < 0:
		return c.Sprintf("OVERDUE %dd", -daysLeft)
	case daysLeft == 0:
		return c.Sprint("due today")
	case daysLeft == 1:
		return c.Sprint("due tomorrow")
	default:
		return c.Sprintf("due in %dd", daysLeft)
	}
}

// LocationAnnotation renders where a task lives: ‹category› or ‹category/project›.
func LocationAnnotation(category, project string) string {
	loc := category
	if project != "" {
		if loc != "" {
			loc += "/" + project
		} else {
			loc = project
		}
	}
	if loc == "" {
		return ""
	}
	return "  " + locColor.Sprintf("‹%s›", loc)
}

func TaskLine(t *model.Task, o Opts) string {
	status := fmt.Sprintf("[%s]", t.Status)

	var tags string
	if len(t.Tags) > 0 {
		tags = " " + tagColor.Sprint("#"+strings.Join(t.Tags, " #"))
	}

	var stale string
	if t.IsActive() {
		age := t.DaysSinceUpdate()
		if o.StaleCritDays > 0 && age > o.StaleCritDays {
			stale = staleCrit.Sprintf(" (%dd stale)", age)
		} else if o.StaleWarnDays > 0 && age > o.StaleWarnDays {
			stale = staleWarn.Sprintf(" (%dd stale)", age)
		}
	}

	total, done := t.SubTaskStats()
	var progress string
	if total > 0 {
		progress = dimColor.Sprintf(" [%d/%d]", done, total)
	}

	var due string
	if t.HasDue() && t.IsActive() {
		days := t.DaysUntilDue()
		due = "  " + DueCountdown(days, dueColor(days, o.DueSoonDays))
	}

	var loc string
	if o.ShowLocation {
		loc = LocationAnnotation(t.Category, t.Project)
	}

	sc := statusColor(t.Status)
	if t.Status == model.StatusNow {
		return fmt.Sprintf("%s %s %s%s%s%s%s%s",
			nowColor.Sprint(t.ID), nowColor.Sprint(status), boldColor.Sprint(t.Title), tags, progress, stale, due, loc)
	}
	return fmt.Sprintf("%s %s %s%s%s%s%s%s",
		sc.Sprint(t.ID), sc.Sprint(status), t.Title, tags, progress, stale, due, loc)
}

func TaskList(tasks []*model.Task, o Opts) {
	for _, t := range tasks {
		fmt.Println(TaskLine(t, o))
	}
}

// TaskTree renders tasks grouped by category and project for scan-friendly list output.
func TaskTree(tasks []*model.Task, o Opts) {
	treeOpts := o
	treeOpts.ShowLocation = false

	groups := map[taskTreeLocation]*taskTreeGroup{}
	for _, t := range tasks {
		location := taskTreeLocation{category: t.Category, root: t.Category == ""}
		g := groups[location]
		if g == nil {
			g = &taskTreeGroup{projects: map[string][]*model.Task{}}
			groups[location] = g
		}
		if t.Project == "" {
			g.direct = append(g.direct, t)
			continue
		}
		g.projects[t.Project] = append(g.projects[t.Project], t)
	}

	for _, location := range sortedTreeLocations(groups) {
		fmt.Println(boldColor.Sprint(location.label()))
		g := groups[location]
		projects := sortedKeys(g.projects)
		totalChildren := len(projects) + len(g.direct)
		childIndex := 0

		for _, project := range projects {
			childIndex++
			lastProject := childIndex == totalChildren
			fmt.Printf("%s %s\n", branch(lastProject), cyanColor.Sprint(project))
			for i, t := range g.projects[project] {
				lastTask := i == len(g.projects[project])-1
				fmt.Printf("%s%s %s\n", trunk(lastProject), branch(lastTask), TaskLine(t, treeOpts))
			}
		}
		for _, t := range g.direct {
			childIndex++
			fmt.Printf("%s %s\n", branch(childIndex == totalChildren), TaskLine(t, treeOpts))
		}
	}
}

type taskTreeGroup struct {
	direct   []*model.Task
	projects map[string][]*model.Task
}

type taskTreeLocation struct {
	category string
	root     bool
}

func (l taskTreeLocation) label() string {
	if l.root {
		return "./"
	}
	return l.category
}

func sortedTreeLocations(m map[taskTreeLocation]*taskTreeGroup) []taskTreeLocation {
	keys := make([]taskTreeLocation, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].label() < keys[j].label()
	})
	return keys
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func branch(last bool) string {
	if last {
		return "└─"
	}
	return "├─"
}

func trunk(last bool) string {
	if last {
		return "   "
	}
	return "│  "
}

func TaskJSON(tasks []*model.Task) error {
	type jsonTask struct {
		ID       string   `json:"id"`
		Title    string   `json:"title"`
		Status   string   `json:"status"`
		Tags     []string `json:"tags,omitempty"`
		Due      string   `json:"due,omitempty"`
		Category string   `json:"category,omitempty"`
		Project  string   `json:"project,omitempty"`
		Created  string   `json:"created"`
		Updated  string   `json:"updated"`
		AgeDays  int      `json:"age_days"`
	}
	out := make([]jsonTask, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, jsonTask{
			ID: t.ID, Title: t.Title, Status: t.Status, Tags: t.Tags, Due: t.Due,
			Category: t.Category, Project: t.Project,
			Created: t.Created.Format("2006-01-02"), Updated: t.Updated.Format("2006-01-02"),
			AgeDays: t.AgeDays(),
		})
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func NextActions(tasks []*model.Task) {
	for _, t := range tasks {
		fmt.Printf("%s %s → %s\n", boldColor.Sprint(t.ID), t.Title, cyanColor.Sprint(t.NextAction()))
	}
}

// --- goals ---

var (
	goalGreen  = color.New(color.FgGreen)
	goalYellow = color.New(color.FgYellow)
	goalRed    = color.New(color.FgRed, color.Bold)
)

func goalColor(daysLeft int) *color.Color {
	switch {
	case daysLeft > 14:
		return goalGreen
	case daysLeft >= 4:
		return goalYellow
	default:
		return goalRed
	}
}

func progressBar(current, target int, c *color.Color) string {
	const width = 12
	ratio := float64(current) / float64(target)
	if ratio > 1 {
		ratio = 1
	}
	filled := int(ratio * width)
	return c.Sprint(strings.Repeat("█", filled)) + dimColor.Sprint(strings.Repeat("░", width-filled))
}

func GoalLine(g *model.Goal) string {
	days := g.DaysLeft()
	c := goalColor(days)
	var countdown string
	switch {
	case days < 0:
		countdown = c.Sprintf("OVERDUE %dd", -days)
	case days == 0:
		countdown = c.Sprint("due today")
	case days == 1:
		countdown = c.Sprint("1 day to go")
	default:
		countdown = c.Sprintf("%d days to go", days)
	}
	if !g.HasMetric() {
		return fmt.Sprintf("  %-24s %s", g.Title, countdown)
	}
	metricStr := fmt.Sprintf("%d/%d %s", g.Current, g.Target, g.Metric)
	return fmt.Sprintf("  %-24s %-18s %s  %s", g.Title, metricStr, progressBar(g.Current, g.Target, c), countdown)
}

func Goals(goals []model.Goal) {
	sort.SliceStable(goals, func(i, j int) bool { return goals[i].DaysLeft() < goals[j].DaysLeft() })
	for i := range goals {
		fmt.Println(GoalLine(&goals[i]))
	}
}

func ProjectStatusColor(status string) *color.Color {
	switch status {
	case model.ProjectStatusNext:
		return cyanColor
	case model.ProjectStatusDone:
		return doneColor
	}
	return color.New(color.FgWhite)
}

// FileTitle returns a human label for a note file: its first markdown heading,
// else the filename without extension.
func FileTitle(path string) string {
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if strings.HasPrefix(line, "#") {
				return strings.TrimSpace(strings.TrimLeft(line, "# "))
			}
		}
	}
	base := strings.TrimSuffix(filepathBase(path), ".md")
	return base
}

func filepathBase(p string) string {
	if i := strings.LastIndexAny(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}
