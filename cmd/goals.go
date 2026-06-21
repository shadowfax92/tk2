package cmd

import (
	"fmt"

	"github.com/nickhudkins/tk2/render"
	"github.com/spf13/cobra"
)

var goalsCmd = &cobra.Command{
	Use:         "goals",
	Short:       "Show goals (`tk goals edit` to edit)",
	Aliases:     []string{"g"},
	Annotations: map[string]string{"group": "Organize:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		_ = st.EnsureGoals()
		goals, err := st.ReadGoals()
		if err != nil {
			return err
		}
		if len(goals) == 0 {
			fmt.Println("No goals yet. `tk goals edit` to add some.")
			return nil
		}
		render.Goals(goals)
		return nil
	},
}

var goalsEditCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit goals.yaml",
	RunE: func(cmd *cobra.Command, args []string) error {
		_ = st.EnsureGoals()
		return editFile(st.GoalsPath())
	},
}

func init() {
	goalsCmd.AddCommand(goalsEditCmd)
	rootCmd.AddCommand(goalsCmd)
}
