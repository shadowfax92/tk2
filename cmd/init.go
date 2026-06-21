package cmd

import (
	"fmt"

	"github.com/nickhudkins/tk2/config"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:         "init",
	Short:       "Scaffold the task tree (AGENTS.md, dirs) and a sample config",
	Annotations: map[string]string{"group": "Organize:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := config.Init()
		if err != nil {
			return err
		}
		if err := st.EnsureScaffold(); err != nil {
			return err
		}
		fmt.Printf("Initialized tk tree at %s\n", st.Root)
		fmt.Printf("Config at %s\n", p)
		fmt.Println("Edit the config's `root` if you want the tree elsewhere, then `tk add \"first task\"`.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
