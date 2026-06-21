package cmd

import (
	"fmt"
	"os"

	"github.com/nickhudkins/tk2/model"
	"github.com/spf13/cobra"
)

var arcCmd = &cobra.Command{
	Use:         "arc [id...]",
	Short:       "Archive tasks — done, cancel, or shelve (fzf if no id)",
	Aliases:     []string{"archive"},
	Annotations: map[string]string{"group": "Tasks:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		var tasks []*model.Task
		if len(args) > 0 {
			tasks = resolveArgs(args)
		} else {
			if err := requireFzf(); err != nil {
				return err
			}
			tasks = pickTasks("archive (done / cancel / shelve)", nil)
		}
		for _, t := range tasks {
			id, title := t.ID, t.Title
			if err := st.Archive(t); err != nil {
				fmt.Fprintf(os.Stderr, "skip %s: %v\n", id, err)
				continue
			}
			fmt.Printf("Archived %s: %s\n", id, title)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(arcCmd)
}
