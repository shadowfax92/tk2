package cmd

import (
	"fmt"
	"sort"

	"github.com/nickhudkins/tk2/model"
	"github.com/nickhudkins/tk2/render"
	"github.com/nickhudkins/tk2/store"
	"github.com/spf13/cobra"
)

var (
	lsStatus string
	lsCat    string
	lsProj   string
	lsInbox  bool
	lsDue    bool
)

var listCmd = &cobra.Command{
	Use:         "list",
	Short:       "List active tasks",
	Aliases:     []string{"ls", "l"},
	Annotations: map[string]string{"group": "Views:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := st.List(listMatchesFlags)
		if err != nil {
			return err
		}
		if lsDue {
			sort.SliceStable(tasks, func(i, j int) bool {
				return tasks[i].DaysUntilDue() < tasks[j].DaysUntilDue()
			})
		}
		if jsonOutput {
			return render.TaskJSON(tasks)
		}
		if len(tasks) == 0 {
			fmt.Println("No tasks.")
			return nil
		}
		if lsDue {
			render.TaskList(tasks, renderOpts(true))
			return nil
		}
		render.TaskTree(tasks, renderOpts(true))
		return nil
	},
}

func init() {
	listCmd.Flags().StringVar(&lsStatus, "status", "", "Filter by status (todo|next|now|backlog)")
	listCmd.Flags().StringVar(&lsCat, "cat", "", "Filter by category")
	listCmd.Flags().StringVar(&lsProj, "proj", "", "Filter by project slug")
	listCmd.Flags().BoolVar(&lsInbox, "inbox", false, "Inbox only")
	listCmd.Flags().BoolVar(&lsDue, "due", false, "Only tasks with a due date, nearest first")
	rootCmd.AddCommand(listCmd)
}

func listMatchesFlags(t *model.Task) bool {
	if lsStatus == "" && !model.VisibleByDefault(t.Status) {
		return false
	}
	if lsStatus != "" && t.Status != lsStatus {
		return false
	}
	if lsCat != "" && t.Category != lsCat {
		return false
	}
	if lsProj != "" && t.Project != lsProj {
		return false
	}
	if lsInbox && t.Category != store.InboxDir {
		return false
	}
	if lsDue && !t.HasDue() {
		return false
	}
	return true
}
