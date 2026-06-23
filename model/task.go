package model

import (
	"bufio"
	"os"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Task statuses; backlog is parked outside the active planning flow.
const (
	StatusTodo    = "todo"
	StatusNext    = "next"
	StatusNow     = "now"
	StatusBacklog = "backlog"
)

// StatusOrder is the natural promotion flow: todo -> next -> now.
var StatusOrder = []string{StatusTodo, StatusNext, StatusNow}

var StatusChoices = []string{StatusTodo, StatusNext, StatusNow, StatusBacklog}

var BacklogTargetStatuses = []string{StatusTodo, StatusNext, StatusNow}

func statusIn(status string, statuses []string) bool {
	for _, s := range statuses {
		if status == s {
			return true
		}
	}
	return false
}

// StatusCanBeSet reports whether status is one of the task statuses the CLI offers.
func StatusCanBeSet(status string) bool {
	return statusIn(status, StatusChoices)
}

// BacklogTargetStatus reports whether backlog items can be promoted to status.
func BacklogTargetStatus(status string) bool {
	return statusIn(status, BacklogTargetStatuses)
}

// VisibleByDefault reports whether status belongs in everyday task views.
func VisibleByDefault(status string) bool {
	return status != StatusBacklog
}

// StatusRank orders statuses for display (now first).
func StatusRank(s string) int {
	switch s {
	case StatusNow:
		return 0
	case StatusNext:
		return 1
	case StatusTodo:
		return 2
	case StatusBacklog:
		return 3
	}
	return 4
}

// Task is a single markdown file. Category/Project/Path are derived from the
// file's location on disk and are never serialized into frontmatter.
type Task struct {
	ID      string    `yaml:"id"`
	Title   string    `yaml:"title"`
	Status  string    `yaml:"status"`
	Due     string    `yaml:"due,omitempty"`
	Tags    []string  `yaml:"tags,omitempty"`
	Created time.Time `yaml:"created"`
	Updated time.Time `yaml:"updated"`

	Body     string `yaml:"-"`
	Path     string `yaml:"-"`
	Category string `yaml:"-"`
	Project  string `yaml:"-"`
}

func (t *Task) HasDue() bool { return t.Due != "" }

func (t *Task) DueTime() (time.Time, error) { return time.Parse("2006-01-02", t.Due) }

func (t *Task) DaysUntilDue() int {
	d, err := t.DueTime()
	if err != nil {
		return 0
	}
	return daysBetween(time.Now(), d)
}

// daysBetween returns whole calendar days from a's local date to b's date,
// comparing date components only (avoids the UTC-truncation off-by-one).
func daysBetween(a, b time.Time) int {
	ad := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	bd := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(bd.Sub(ad).Hours() / 24)
}

func (t *Task) IsActive() bool {
	switch t.Status {
	case StatusTodo, StatusNext, StatusNow:
		return true
	}
	return false
}

func (t *Task) AgeDays() int         { return int(time.Since(t.Created).Hours() / 24) }
func (t *Task) DaysSinceUpdate() int { return int(time.Since(t.Updated).Hours() / 24) }

// Advance/Demote walk the status flow, returning "" past the ends.
func Advance(status string) string {
	for i, s := range StatusOrder {
		if s == status && i+1 < len(StatusOrder) {
			return StatusOrder[i+1]
		}
	}
	return ""
}

func Demote(status string) string {
	for i, s := range StatusOrder {
		if s == status && i > 0 {
			return StatusOrder[i-1]
		}
	}
	return ""
}

// NextAction returns the first unchecked subtask, or the title if none.
func (t *Task) NextAction() string {
	scanner := bufio.NewScanner(strings.NewReader(t.Body))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "- [ ] ") {
			return strings.TrimPrefix(line, "- [ ] ")
		}
	}
	return t.Title
}

func (t *Task) SubTaskStats() (total, done int) {
	scanner := bufio.NewScanner(strings.NewReader(t.Body))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		switch {
		case strings.HasPrefix(line, "- [ ] "):
			total++
		case strings.HasPrefix(line, "- [x] "), strings.HasPrefix(line, "- [X] "):
			total++
			done++
		}
	}
	return total, done
}

func ParseFile(path string) (*Task, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	t, err := ParseTask(data)
	if err != nil {
		return nil, err
	}
	t.Path = path
	return t, nil
}

func ParseTask(data []byte) (*Task, error) {
	fm, body, err := splitFrontmatter(data)
	if err != nil {
		return nil, err
	}
	var t Task
	if err := yaml.Unmarshal([]byte(fm), &t); err != nil {
		return nil, err
	}
	t.Body = body
	if t.Status == "" {
		t.Status = StatusTodo
	}
	return &t, nil
}

func (t *Task) Serialize() ([]byte, error) {
	type fmTask struct {
		ID      string    `yaml:"id"`
		Title   string    `yaml:"title"`
		Status  string    `yaml:"status"`
		Due     string    `yaml:"due,omitempty"`
		Tags    []string  `yaml:"tags,omitempty"`
		Created time.Time `yaml:"created"`
		Updated time.Time `yaml:"updated"`
	}
	fm, err := yaml.Marshal(fmTask{t.ID, t.Title, t.Status, t.Due, t.Tags, t.Created, t.Updated})
	if err != nil {
		return nil, err
	}
	return buildDoc(fm, t.Body), nil
}

func (t *Task) SaveTo(path string) error {
	data, err := t.Serialize()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Slugify turns a title into a filesystem-safe slug: lowercase alphanumerics,
// dash-separated, length-capped. Dots are dropped so the "<slug>.<id>.md" form
// stays unambiguous to parse.
func Slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	const max = 48
	if len(out) > max {
		out = strings.Trim(out[:max], "-")
	}
	if out == "" {
		out = "task"
	}
	return out
}

var idRe = regexp.MustCompile(`^[a-z]{3}$`)

// IDFromFilename extracts the 3-letter id from "<slug>.<id>.md" or "<id>.md".
// ok is false for non-task files (notes, assets, _index.md, daily notes).
func IDFromFilename(name string) (id string, ok bool) {
	if !strings.HasSuffix(name, ".md") {
		return "", false
	}
	base := strings.TrimSuffix(name, ".md")
	if i := strings.LastIndex(base, "."); i >= 0 {
		id = base[i+1:]
	} else {
		id = base
	}
	if idRe.MatchString(id) {
		return id, true
	}
	return "", false
}

func IsValidID(id string) bool { return idRe.MatchString(id) }

func TaskFilename(slug, id string) string {
	if slug == "" {
		return id + ".md"
	}
	return slug + "." + id + ".md"
}
