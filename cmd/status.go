package cmd

import (
	"fmt"
	"os"

	"github.com/nickhudkins/tk2/model"
	"github.com/spf13/cobra"
)

// runSetStatus sets one status across explicit ids, or via fzf multi-select when
// no ids are given.
func runSetStatus(status string, args []string) error {
	var tasks []*model.Task
	if len(args) > 0 {
		tasks = resolveArgs(args)
	} else {
		if err := requireFzf(); err != nil {
			return err
		}
		tasks = pickTasks(fmt.Sprintf("select tasks → %s", status), func(t *model.Task) bool { return t.Status != status })
	}
	for _, t := range tasks {
		prev := t.Status
		if err := st.SetStatus(t, status); err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", t.ID, err)
			continue
		}
		fmt.Printf("%s: %s → %s  %s\n", t.ID, prev, status, t.Title)
	}
	return nil
}

var nowCmd = &cobra.Command{
	Use:         "now [id...]",
	Short:       "Set tasks to now (fzf multi-select if no id)",
	Aliases:     []string{"w"},
	Annotations: map[string]string{"group": "Tasks:"},
	RunE:        func(cmd *cobra.Command, args []string) error { return runSetStatus(model.StatusNow, args) },
}

var nextCmd = &cobra.Command{
	Use:         "next [id...]",
	Short:       "Set tasks to next (fzf multi-select if no id)",
	Aliases:     []string{"n"},
	Annotations: map[string]string{"group": "Tasks:"},
	RunE:        func(cmd *cobra.Command, args []string) error { return runSetStatus(model.StatusNext, args) },
}

var todoCmd = &cobra.Command{
	Use:         "todo [id...]",
	Short:       "Set tasks back to todo (fzf multi-select if no id)",
	Annotations: map[string]string{"group": "Tasks:"},
	RunE:        func(cmd *cobra.Command, args []string) error { return runSetStatus(model.StatusTodo, args) },
}

func init() {
	rootCmd.AddCommand(nowCmd, nextCmd, todoCmd)
}
