package cmd

import (
	"fmt"
	"strings"

	"github.com/nickhudkins/tk2/model"
	"github.com/nickhudkins/tk2/render"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:         "search [query...]",
	Short:       "Search tasks by title or body",
	Aliases:     []string{"s"},
	Annotations: map[string]string{"group": "Views:"},
	Args:        cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		q := strings.ToLower(strings.Join(args, " "))
		tasks, err := st.List(func(t *model.Task) bool {
			if !model.VisibleByDefault(t.Status) {
				return false
			}
			return strings.Contains(strings.ToLower(t.Title), q) ||
				strings.Contains(strings.ToLower(t.Body), q)
		})
		if err != nil {
			return err
		}
		if jsonOutput {
			return render.TaskJSON(tasks)
		}
		if len(tasks) == 0 {
			fmt.Println("No matches.")
			return nil
		}
		render.TaskList(tasks, renderOpts(true))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
