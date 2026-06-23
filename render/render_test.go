package render

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fatih/color"
	"github.com/nickhudkins/tk2/model"
)

func TestTaskTreeGroupsByCategoryAndProject(t *testing.T) {
	out := captureOutput(t, func() {
		TaskTree([]*model.Task{
			task("aaa", "Fix auth", model.StatusNow, "work", "api"),
			task("bbb", "Write launch notes", model.StatusTodo, "work", ""),
			task("ccc", "Buy milk", model.StatusTodo, "home", ""),
		}, Opts{})
	})

	assertContainsInOrder(t, out,
		"home\n",
		"└─ ccc [todo] Buy milk\n",
		"work\n",
		"├─ api\n",
		"│  └─ aaa [now] Fix auth\n",
		"└─ bbb [todo] Write launch notes\n",
	)
}

func TestTaskTreeRendersInboxWithoutLocationAnnotation(t *testing.T) {
	out := captureOutput(t, func() {
		TaskTree([]*model.Task{
			task("aaa", "Triage this", model.StatusTodo, "inbox", ""),
		}, Opts{ShowLocation: true})
	})

	assertContainsInOrder(t, out,
		"inbox\n",
		"└─ aaa [todo] Triage this\n",
	)
	if strings.Contains(out, "‹inbox›") {
		t.Fatalf("tree leaf repeated location annotation: %q", out)
	}
}

func TestTaskTreeKeepsRootTasksSeparateFromRootCategory(t *testing.T) {
	out := captureOutput(t, func() {
		TaskTree([]*model.Task{
			task("aaa", "Loose root task", model.StatusTodo, "", ""),
			task("bbb", "Root category task", model.StatusTodo, "root", ""),
		}, Opts{})
	})

	assertContainsInOrder(t, out,
		"./\n",
		"└─ aaa [todo] Loose root task\n",
		"root\n",
		"└─ bbb [todo] Root category task\n",
	)
}

func task(id, title, status, category, project string) *model.Task {
	now := time.Now()
	return &model.Task{
		ID:       id,
		Title:    title,
		Status:   status,
		Category: category,
		Project:  project,
		Created:  now,
		Updated:  now,
	}
}

func captureOutput(t *testing.T, fn func()) string {
	t.Helper()
	oldNoColor := color.NoColor
	color.NoColor = true
	defer func() { color.NoColor = oldNoColor }()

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

func assertContainsInOrder(t *testing.T, got string, parts ...string) {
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
