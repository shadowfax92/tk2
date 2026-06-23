package cmd

import (
	"slices"
	"testing"

	"github.com/nickhudkins/tk2/config"
	"github.com/nickhudkins/tk2/model"
	"github.com/nickhudkins/tk2/store"
)

func TestBacklogCommandHasTwoLetterAlias(t *testing.T) {
	if !slices.Contains(backlogCmd.Aliases, "bl") {
		t.Fatalf("aliases = %v, want bl", backlogCmd.Aliases)
	}
}

func TestTaskPickerFilterHidesBacklogByDefault(t *testing.T) {
	todo := &model.Task{Status: model.StatusTodo}
	backlog := &model.Task{Status: model.StatusBacklog}

	filter := taskPickerFilter(nil, false)
	if !filter(todo) {
		t.Fatal("todo should be visible")
	}
	if filter(backlog) {
		t.Fatal("backlog should be hidden")
	}

	backlogOnly := taskPickerFilter(func(t *model.Task) bool {
		return t.Status == model.StatusBacklog
	}, true)
	if !backlogOnly(backlog) {
		t.Fatal("backlog-specific filter should include backlog")
	}
	if backlogOnly(todo) {
		t.Fatal("backlog-specific filter should reject todo")
	}
}

func TestListFilterHidesBacklogUnlessExplicit(t *testing.T) {
	resetListFlags := func() {
		lsStatus = ""
		lsCat = ""
		lsProj = ""
		lsInbox = false
		lsDue = false
	}
	resetListFlags()
	defer resetListFlags()

	backlog := &model.Task{Status: model.StatusBacklog}
	if listMatchesFlags(backlog) {
		t.Fatal("default list should hide backlog")
	}

	lsStatus = model.StatusBacklog
	if !listMatchesFlags(backlog) {
		t.Fatal("explicit backlog status filter should include backlog")
	}
}

func TestRunBacklogSetsExplicitIDs(t *testing.T) {
	oldStore := st
	defer func() { st = oldStore }()

	cfg := config.Defaults()
	cfg.Root = t.TempDir()
	cfg.Sync.SymlinkAgents = false

	var err error
	st, err = store.New(&cfg)
	if err != nil {
		t.Fatal(err)
	}

	task, err := st.Add("park this", "", model.StatusTodo, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := runBacklog([]string{task.ID}); err != nil {
		t.Fatal(err)
	}

	got, err := st.Resolve(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.StatusBacklog {
		t.Fatalf("status = %q, want backlog", got.Status)
	}
}
