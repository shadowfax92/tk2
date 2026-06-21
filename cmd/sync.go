package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:         "sync",
	Short:       "Reconcile ids, timestamps, and AGENTS.md symlinks",
	Annotations: map[string]string{"group": "Organize:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := st.Sync()
		if err != nil {
			return err
		}
		fmt.Printf("Synced %d tasks — ids fixed: %d, symlinks: %d\n", r.Tasks, r.IDFixed, r.Symlinks)
		if len(r.Orphans) > 0 {
			fmt.Printf("%d task-named files failed to parse:\n", len(r.Orphans))
			for _, o := range r.Orphans {
				fmt.Printf("  %s\n", o)
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
