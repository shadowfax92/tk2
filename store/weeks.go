package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (s *Store) WeekDirName(t time.Time) string {
	y, w := t.ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}

func (s *Store) WeekDir(t time.Time) string {
	return filepath.Join(s.WeeksPath(), s.WeekDirName(t))
}

func (s *Store) DayPath(t time.Time) string {
	return filepath.Join(s.WeekDir(t), t.Format("2006-01-02-Mon")+".md")
}

func (s *Store) dayTemplatePath() string {
	return filepath.Join(s.WeeksPath(), "_day.template.md")
}

// EnsureDay creates the day's note from the template if missing; returns its path.
func (s *Store) EnsureDay(t time.Time) (string, error) {
	path := s.DayPath(t)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(s.renderDayTemplate(t)), 0644)
}

func (s *Store) renderDayTemplate(t time.Time) string {
	tmpl, err := os.ReadFile(s.dayTemplatePath())
	if err != nil {
		tmpl = []byte(defaultDayTemplate)
	}
	out := string(tmpl)
	out = strings.ReplaceAll(out, "{{date}}", t.Format("2006-01-02"))
	out = strings.ReplaceAll(out, "{{day}}", t.Format("Monday"))
	out = strings.ReplaceAll(out, "{{long}}", t.Format("Monday, Jan 2 2006"))
	return out
}

func (s *Store) ListWeeks() ([]string, error) {
	entries, err := os.ReadDir(s.WeeksPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var weeks []string
	for _, e := range entries {
		if e.IsDir() {
			weeks = append(weeks, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(weeks)))
	return weeks, nil
}

func (s *Store) EnsureDayTemplate() error {
	p := s.dayTemplatePath()
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	if err := os.MkdirAll(s.WeeksPath(), 0755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(defaultDayTemplate), 0644)
}

const defaultDayTemplate = `# {{long}}

## Plan
- [ ]

## Notes

## Done
`
