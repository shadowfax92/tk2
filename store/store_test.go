package store

import (
	"strings"
	"testing"

	"github.com/nickhudkins/tk2/config"
	"github.com/nickhudkins/tk2/model"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	cfg := config.Defaults()
	cfg.Root = t.TempDir()
	cfg.Sync.SymlinkAgents = false
	s, err := New(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAddResolveList(t *testing.T) {
	s := newTestStore(t)
	a, err := s.Add("first task", "", model.StatusTodo, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !model.IsValidID(a.ID) {
		t.Errorf("invalid id %q", a.ID)
	}
	if a.Category != InboxDir {
		t.Errorf("category = %q, want inbox", a.Category)
	}
	got, err := s.Resolve(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "first task" {
		t.Errorf("resolved title = %q", got.Title)
	}
	if tasks, _ := s.List(nil); len(tasks) != 1 {
		t.Errorf("list len = %d, want 1", len(tasks))
	}
}

func TestUniqueIDs(t *testing.T) {
	s := newTestStore(t)
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		a, err := s.Add("t", "", model.StatusTodo, nil, "", "")
		if err != nil {
			t.Fatal(err)
		}
		if seen[a.ID] {
			t.Fatalf("duplicate id %q", a.ID)
		}
		seen[a.ID] = true
	}
}

func TestMoveAndLocate(t *testing.T) {
	s := newTestStore(t)
	a, _ := s.Add("task", "", model.StatusTodo, nil, "", "")
	cat, _ := s.EnsureCategory("Work")
	if err := s.Move(a, s.CategoryDir(cat)); err != nil {
		t.Fatal(err)
	}
	if a.Category != "work" || a.Project != "" {
		t.Errorf("after category move: cat=%q proj=%q", a.Category, a.Project)
	}
	p, err := s.AddProject("work", "API", model.ProjectStatusTodo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Move(a, p.Path); err != nil {
		t.Fatal(err)
	}
	if a.Category != "work" || a.Project != "api" {
		t.Errorf("after project move: cat=%q proj=%q", a.Category, a.Project)
	}
}

func TestArchiveLeavesActive(t *testing.T) {
	s := newTestStore(t)
	a, _ := s.Add("done it", "", model.StatusTodo, nil, "", "")
	if err := s.Archive(a); err != nil {
		t.Fatal(err)
	}
	if tasks, _ := s.List(nil); len(tasks) != 0 {
		t.Errorf("archived task still active (%d)", len(tasks))
	}
	if rel := relativeTo(s.Root, a.Path); !strings.HasPrefix(rel, ArchiveDir+"/") {
		t.Errorf("archived path = %q, want under archive/", rel)
	}
}

func TestCategoryTaskCountExcludesBacklog(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Add("visible", "", model.StatusTodo, nil, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add("parked", "", model.StatusBacklog, nil, "", ""); err != nil {
		t.Fatal(err)
	}
	if got := s.CategoryTaskCount(InboxDir); got != 1 {
		t.Fatalf("category task count = %d, want 1", got)
	}
}

func TestProjects(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.AddProject("work", "API Rewrite", model.ProjectStatusNext); err != nil {
		t.Fatal(err)
	}
	projs, _ := s.Projects()
	if len(projs) != 1 || projs[0].Slug != "api-rewrite" || projs[0].Category != "work" {
		t.Fatalf("projects = %+v", projs)
	}
	if projs[0].Status != model.ProjectStatusNext {
		t.Errorf("project status = %q", projs[0].Status)
	}
}

func TestFocus(t *testing.T) {
	s := newTestStore(t)
	f, err := s.SetFocus([]string{"work"}, []string{"api"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !f.Matches("work", "") {
		t.Error("should match focused category")
	}
	if !f.Matches("other", "api") {
		t.Error("should match focused project")
	}
	if f.Matches("other", "") {
		t.Error("should not match unfocused")
	}
	if got := s.ReadFocus(); got == nil || len(got.Categories) != 1 {
		t.Error("ReadFocus did not round-trip")
	}
	_ = s.ClearFocus()
	if s.ReadFocus() != nil {
		t.Error("focus not cleared")
	}
}

func relativeTo(root, path string) string {
	r := strings.TrimPrefix(path, root)
	return strings.TrimPrefix(r, "/")
}
