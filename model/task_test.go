package model

import (
	"testing"
	"time"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Build X for the Z release": "build-x-for-the-z-release",
		"Fix v1.2 bug!!":            "fix-v1-2-bug",
		"   ":                       "task",
		"café":                      "caf",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIDFromFilename(t *testing.T) {
	good := map[string]string{
		"build-x.kzf.md": "kzf",
		"abc.md":         "abc",
	}
	for name, want := range good {
		id, ok := IDFromFilename(name)
		if !ok || id != want {
			t.Errorf("IDFromFilename(%q) = %q,%v want %q", name, id, ok, want)
		}
	}
	for _, name := range []string{"research.md", "_index.md", "2026-06-15-Mon.md", "notes.v2.md", "x.md", "file.txt"} {
		if _, ok := IDFromFilename(name); ok {
			t.Errorf("IDFromFilename(%q) should be a non-task", name)
		}
	}
}

func TestTaskRoundtrip(t *testing.T) {
	now := time.Now().Round(time.Second)
	orig := &Task{ID: "kzf", Title: "hello", Status: "now", Tags: []string{"a", "b"}, Due: "2026-01-02", Created: now, Updated: now, Body: "line1\nline2\n"}
	data, err := orig.Serialize()
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseTask(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != orig.ID || got.Title != orig.Title || got.Status != orig.Status || got.Due != orig.Due {
		t.Errorf("roundtrip mismatch: %+v", got)
	}
	if len(got.Tags) != 2 || got.Tags[0] != "a" {
		t.Errorf("tags mismatch: %v", got.Tags)
	}
	if got.Body != "line1\nline2\n" {
		t.Errorf("body mismatch: %q", got.Body)
	}
}

func TestDaysBetween(t *testing.T) {
	// Late-evening local time must not bleed into the next UTC day.
	a := time.Date(2026, 6, 20, 23, 0, 0, 0, time.FixedZone("PDT", -7*3600))
	b := time.Date(2026, 6, 22, 0, 0, 0, 0, time.UTC)
	if d := daysBetween(a, b); d != 2 {
		t.Errorf("daysBetween = %d, want 2", d)
	}
}

func TestAdvanceDemote(t *testing.T) {
	if Advance("todo") != "next" || Advance("next") != "now" || Advance("now") != "" {
		t.Error("advance flow wrong")
	}
	if Demote("now") != "next" || Demote("todo") != "" {
		t.Error("demote flow wrong")
	}
}

func TestBacklogStatusRelationships(t *testing.T) {
	backlog := &Task{Status: StatusBacklog}
	if backlog.IsActive() {
		t.Error("backlog should not be active")
	}
	if StatusRank(StatusBacklog) <= StatusRank(StatusTodo) {
		t.Error("backlog should sort after todo")
	}
	if Advance(StatusBacklog) != "" || Demote(StatusBacklog) != "" {
		t.Error("backlog should not be in the promotion flow")
	}
	if !StatusCanBeSet(StatusBacklog) {
		t.Error("backlog should be selectable as a status")
	}
	if BacklogTargetStatus(StatusBacklog) {
		t.Error("backlog should not be a promotion target")
	}
	for _, status := range []string{StatusTodo, StatusNext, StatusNow} {
		if !BacklogTargetStatus(status) {
			t.Fatalf("%s should be a backlog promotion target", status)
		}
	}
}

func TestSubTaskStats(t *testing.T) {
	task := &Task{Body: "- [ ] a\n- [x] b\n- [X] c\nnope\n"}
	total, done := task.SubTaskStats()
	if total != 3 || done != 2 {
		t.Errorf("subtasks = %d/%d, want 3/2", total, done)
	}
}
