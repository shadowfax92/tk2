package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fatih/color"
	"github.com/nickhudkins/tk2/config"
	"github.com/nickhudkins/tk2/model"
	"github.com/nickhudkins/tk2/store"
)

func TestListCommandUsesTaskTree(t *testing.T) {
	s := setupListTest(t)
	writeTask(t, s.ProjectDir("work", "api"), "aaa", "Project task", "Project task", model.StatusTodo)

	out := captureStdout(t, func() {
		if err := listCmd.RunE(listCmd, nil); err != nil {
			t.Fatal(err)
		}
	})

	assertOutputContainsInOrder(t, out,
		"work\n",
		"└─ api\n",
		"   └─ aaa [todo] Project task\n",
	)
	if strings.Contains(out, "‹work/api›") {
		t.Fatalf("list tree repeated location annotation: %q", out)
	}
}

func TestListCommandKeepsFlatJSONOutput(t *testing.T) {
	s := setupListTest(t)
	writeTask(t, s.ProjectDir("work", "api"), "aaa", "Project task", "Project task", model.StatusTodo)
	jsonOutput = true

	out := captureStdout(t, func() {
		if err := listCmd.RunE(listCmd, nil); err != nil {
			t.Fatal(err)
		}
	})

	var tasks []struct {
		ID       string `json:"id"`
		Category string `json:"category"`
		Project  string `json:"project"`
	}
	if err := json.Unmarshal([]byte(out), &tasks); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != "aaa" || tasks[0].Category != "work" || tasks[0].Project != "api" {
		t.Fatalf("json tasks = %+v", tasks)
	}
	if strings.Contains(out, "└") {
		t.Fatalf("json output included tree glyphs: %q", out)
	}
}

func TestListCommandDueKeepsFlatNearestFirstOutput(t *testing.T) {
	s := setupListTest(t)
	writeTaskWithDue(t, s.CategoryDir("alpha"), "aaa", "Later", "Later", model.StatusTodo, time.Now().AddDate(0, 0, 10).Format("2006-01-02"))
	writeTaskWithDue(t, s.CategoryDir("zulu"), "bbb", "Soon", "Soon", model.StatusTodo, time.Now().AddDate(0, 0, 1).Format("2006-01-02"))
	lsDue = true

	out := captureStdout(t, func() {
		if err := listCmd.RunE(listCmd, nil); err != nil {
			t.Fatal(err)
		}
	})

	assertOutputContainsInOrder(t, out,
		"bbb [todo] Soon",
		"aaa [todo] Later",
	)
	if strings.Contains(out, "└") {
		t.Fatalf("due output used tree glyphs: %q", out)
	}
	if !strings.Contains(out, "‹zulu›") || !strings.Contains(out, "‹alpha›") {
		t.Fatalf("due output omitted location annotations: %q", out)
	}
}

func TestListCommandEmptyOutput(t *testing.T) {
	setupListTest(t)

	out := captureStdout(t, func() {
		if err := listCmd.RunE(listCmd, nil); err != nil {
			t.Fatal(err)
		}
	})

	if out != "No tasks.\n" {
		t.Fatalf("empty output = %q", out)
	}
}

func setupListTest(t *testing.T) *store.Store {
	t.Helper()
	oldCfg, oldStore := cfg, st
	oldJSON := jsonOutput
	oldStatus, oldCat, oldProj := lsStatus, lsCat, lsProj
	oldInbox, oldDue := lsInbox, lsDue
	oldNoColor := color.NoColor
	t.Cleanup(func() {
		cfg, st = oldCfg, oldStore
		jsonOutput = oldJSON
		lsStatus, lsCat, lsProj = oldStatus, oldCat, oldProj
		lsInbox, lsDue = oldInbox, oldDue
		color.NoColor = oldNoColor
	})

	c := config.Defaults()
	c.Root = t.TempDir()
	c.Sync.SymlinkAgents = false
	cfg = &c
	s, err := store.New(&c)
	if err != nil {
		t.Fatal(err)
	}
	st = s
	jsonOutput = false
	lsStatus, lsCat, lsProj = "", "", ""
	lsInbox, lsDue = false, false
	color.NoColor = true
	return s
}

func writeTask(t *testing.T, dir, id, slug, title, status string) {
	t.Helper()
	writeTaskWithDue(t, dir, id, slug, title, status, "")
}

func writeTaskWithDue(t *testing.T, dir, id, slug, title, status, due string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	task := &model.Task{
		ID:      id,
		Title:   title,
		Status:  status,
		Due:     due,
		Created: now,
		Updated: now,
	}
	if err := task.SaveTo(filepath.Join(dir, model.TaskFilename(slug, id))); err != nil {
		t.Fatal(err)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	fn()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := io.Copy(&b, r); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func assertOutputContainsInOrder(t *testing.T, got string, parts ...string) {
	t.Helper()
	offset := 0
	for _, part := range parts {
		idx := strings.Index(got[offset:], part)
		if idx < 0 {
			t.Fatalf("output missing %q after byte %d:\n%s", part, offset, got)
		}
		offset += idx + len(part)
	}
}
