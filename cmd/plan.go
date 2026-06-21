package cmd

import (
	"fmt"
	"os"

	"github.com/nickhudkins/tk2/model"
	"github.com/spf13/cobra"
)

var planCmd = &cobra.Command{
	Use:         "plan",
	Short:       "Multi-select from todo/next into now",
	Annotations: map[string]string{"group": "Interactive:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireFzf(); err != nil {
			return err
		}
		tasks := pickTasks("plan → now (tab to multi-select)", func(t *model.Task) bool {
			return t.Status == model.StatusTodo || t.Status == model.StatusNext
		})
		if len(tasks) == 0 {
			return nil
		}
		for _, t := range tasks {
			if err := st.SetStatus(t, model.StatusNow); err != nil {
				fmt.Fprintf(os.Stderr, "skip %s: %v\n", t.ID, err)
				continue
			}
			fmt.Printf("now: %s  %s\n", t.ID, t.Title)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(planCmd)
}
