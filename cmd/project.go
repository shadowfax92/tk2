package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/nickhudkins/tk2/model"
	"github.com/nickhudkins/tk2/render"
	"github.com/spf13/cobra"
)

var projCmd = &cobra.Command{
	Use:         "proj",
	Short:       "List projects (also: new, edit, status)",
	Aliases:     []string{"project", "pr"},
	Annotations: map[string]string{"group": "Organize:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		projs, err := st.Projects()
		if err != nil {
			return err
		}
		if len(projs) == 0 {
			fmt.Println("No projects yet. `tk proj new \"Title\"`.")
			return nil
		}
		dim := color.New(color.Faint)
		for _, p := range projs {
			now, next, todo := st.ProjectTaskCounts(p.Slug)
			sc := render.ProjectStatusColor(p.Status)
			fmt.Printf("  %-16s %s  %s  %s\n",
				p.Slug, sc.Sprintf("[%s]", p.Status), p.Title,
				dim.Sprintf("‹%s› (%d now, %d next, %d todo)", p.Category, now, next, todo))
		}
		return nil
	},
}

var projNewCmd = &cobra.Command{
	Use:   "new [title...]",
	Short: "Create a project (fzf-pick its category)",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireFzf(); err != nil {
			return err
		}
		cat, ok := selectCategory(false)
		if !ok {
			return fmt.Errorf("no category selected")
		}
		p, err := st.AddProject(cat, strings.Join(args, " "), model.ProjectStatusTodo)
		if err != nil {
			return err
		}
		fmt.Printf("Created project %s ‹%s›\n", p.Slug, p.Category)
		return nil
	},
}

var projEditCmd = &cobra.Command{
	Use:   "edit [slug]",
	Short: "Edit a project's _index.md (notes + status)",
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := projectArg(args)
		if err != nil || p == nil {
			return err
		}
		return editFile(filepath.Join(p.Path, "_index.md"))
	},
}

var projStatusCmd = &cobra.Command{
	Use:   "status [slug]",
	Short: "Set a project's status (fzf)",
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := projectArg(args)
		if err != nil || p == nil {
			return err
		}
		statuses := strings.Join([]string{model.ProjectStatusTodo, model.ProjectStatusNext, model.ProjectStatusDone}, "\n")
		sel, ok := fzfSelect(statuses, false, "--header", "project status")
		if !ok {
			return nil
		}
		p.Status = strings.TrimSpace(sel[0])
		if err := st.SaveProject(p); err != nil {
			return err
		}
		fmt.Printf("%s → %s\n", p.Slug, p.Status)
		return nil
	},
}

// projectArg resolves a project from an explicit slug arg or an fzf pick.
func projectArg(args []string) (*model.Project, error) {
	if len(args) > 0 {
		return st.GetProject(args[0])
	}
	if err := requireFzf(); err != nil {
		return nil, err
	}
	p, ok := selectProject()
	if !ok {
		return nil, nil
	}
	return p, nil
}

func init() {
	projCmd.AddCommand(projNewCmd, projEditCmd, projStatusCmd)
	rootCmd.AddCommand(projCmd)
}
