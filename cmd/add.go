package cmd

import (
	"fmt"
	"strings"

	"github.com/nickhudkins/tk2/model"
	"github.com/nickhudkins/tk2/render"
	"github.com/spf13/cobra"
)

var (
	addNow  bool
	addNext bool
	addCat  bool
	addProj bool
	addDue  string
	addBody string
	addTags []string
)

var addCmd = &cobra.Command{
	Use:         "add [title...]",
	Short:       "Capture a task to inbox",
	Aliases:     []string{"a"},
	Annotations: map[string]string{"group": "Tasks:"},
	Args:        cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("usage: tk add \"title\"  [-c|-p] [--now|--next] [--due N]")
		}
		title := strings.Join(args, " ")

		status := model.StatusTodo
		if addNext {
			status = model.StatusNext
		}
		if addNow {
			status = model.StatusNow
		}
		due, err := parseDue(addDue)
		if err != nil {
			return err
		}
		tags := normalizeTags(addTags)

		// destDir: inbox unless filing into a category/project at capture time.
		destDir := ""
		switch {
		case addProj:
			p, ok := selectProject()
			if !ok {
				return nil
			}
			destDir = p.Path
		case addCat:
			cat, ok := selectCategory(true)
			if !ok {
				return nil
			}
			destDir = st.CategoryDir(cat)
		}

		t, err := st.Add(title, addBody, status, tags, due, destDir)
		if err != nil {
			return err
		}
		fmt.Println(addedMsg(t))
		return nil
	},
}

func addedMsg(t *model.Task) string {
	msg := fmt.Sprintf("Added %s: %s [%s]", t.ID, t.Title, t.Status)
	if loc := render.LocationAnnotation(t.Category, t.Project); loc != "" {
		msg += loc
	}
	if t.HasDue() {
		msg += fmt.Sprintf("  (due %s)", t.Due)
	}
	return msg
}

func init() {
	addCmd.Flags().BoolVar(&addNow, "now", false, "Capture straight to now")
	addCmd.Flags().BoolVar(&addNext, "next", false, "Capture straight to next")
	addCmd.Flags().BoolVarP(&addCat, "category", "c", false, "Pick a category (fzf) to file into")
	addCmd.Flags().BoolVarP(&addProj, "project", "p", false, "Pick a project (fzf) to file into")
	addCmd.Flags().StringVar(&addDue, "due", "", "Due date (number of days or YYYY-MM-DD)")
	addCmd.Flags().StringVarP(&addBody, "desc", "d", "", "Task body/notes")
	addCmd.Flags().StringSliceVar(&addTags, "tags", nil, "Tags, e.g. --tags api,auth")
	addCmd.MarkFlagsMutuallyExclusive("now", "next")
	addCmd.MarkFlagsMutuallyExclusive("category", "project")
	rootCmd.AddCommand(addCmd)
}
