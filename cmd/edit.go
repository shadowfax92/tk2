package cmd

import (
	"fmt"
	"os"

	"github.com/nickhudkins/tk2/model"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:         "edit [id]",
	Short:       "Open a task in your editor (fzf if no id)",
	Aliases:     []string{"e"},
	Annotations: map[string]string{"group": "Tasks:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		var t *model.Task
		if len(args) > 0 {
			tt, err := st.Resolve(args[0])
			if err != nil {
				return err
			}
			t = tt
		} else {
			if err := requireFzf(); err != nil {
				return err
			}
			ts := pickTasks("edit", nil)
			if len(ts) == 0 {
				return nil
			}
			t = ts[0]
		}
		return editFile(t.Path)
	},
}

var showCmd = &cobra.Command{
	Use:         "show [id]",
	Short:       "Print a task file",
	Annotations: map[string]string{"group": "Views:"},
	Args:        cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		t, err := st.Resolve(args[0])
		if err != nil {
			return err
		}
		data, err := os.ReadFile(t.Path)
		if err != nil {
			return err
		}
		fmt.Print(string(data))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(editCmd, showCmd)
}
