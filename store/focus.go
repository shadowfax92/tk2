package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Focus is the attention filter: while set, the dashboard shows only tasks in
// these categories/projects. It expires at end of day or after a timeout.
type Focus struct {
	Categories []string  `json:"categories"`
	Projects   []string  `json:"projects"`
	SetAt      time.Time `json:"set_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

func (s *Store) focusPath() string { return filepath.Join(s.TkPath(), "focus.json") }

// ReadFocus returns the active focus, or nil if none/expired. Expired focus is
// cleared as a side effect so it self-heals.
func (s *Store) ReadFocus() *Focus {
	data, err := os.ReadFile(s.focusPath())
	if err != nil {
		return nil
	}
	var f Focus
	if json.Unmarshal(data, &f) != nil {
		return nil
	}
	if !f.ExpiresAt.IsZero() && time.Now().After(f.ExpiresAt) {
		_ = s.ClearFocus()
		return nil
	}
	if len(f.Categories) == 0 && len(f.Projects) == 0 {
		return nil
	}
	return &f
}

// SetFocus writes a focus scope. Effective expiry is the earlier of end-of-day
// and (now + timeout) when timeout > 0.
func (s *Store) SetFocus(categories, projects []string, timeout time.Duration) (*Focus, error) {
	now := time.Now()
	expires := endOfDay(now)
	if timeout > 0 {
		if t := now.Add(timeout); t.Before(expires) {
			expires = t
		}
	}
	f := &Focus{Categories: categories, Projects: projects, SetAt: now, ExpiresAt: expires}
	if err := os.MkdirAll(s.TkPath(), 0755); err != nil {
		return nil, err
	}
	data, _ := json.MarshalIndent(f, "", "  ")
	return f, os.WriteFile(s.focusPath(), data, 0644)
}

func (s *Store) ClearFocus() error {
	if err := os.Remove(s.focusPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func endOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 23, 59, 59, 0, t.Location())
}

// Matches reports whether a task's location is within the focus scope (union of
// focused categories and projects).
func (f *Focus) Matches(category, project string) bool {
	for _, c := range f.Categories {
		if c == category {
			return true
		}
	}
	if project != "" {
		for _, p := range f.Projects {
			if p == project {
				return true
			}
		}
	}
	return false
}

func (f *Focus) Remaining() time.Duration {
	if f.ExpiresAt.IsZero() {
		return 0
	}
	return time.Until(f.ExpiresAt)
}

// Label renders the focused scope for the dashboard banner.
func (f *Focus) Label() string {
	parts := append([]string{}, f.Categories...)
	for _, p := range f.Projects {
		parts = append(parts, "PRJ_"+p)
	}
	return strings.Join(parts, " · ")
}
