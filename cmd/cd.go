package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	cdCat  bool
	cdProj bool
)

var cdCmd = &cobra.Command{
	Use:         "cd",
	Short:       "Print a project/category path to cd into (needs shell shim)",
	Annotations: map[string]string{"group": "Organize:"},
	Long: "Prints a directory path on stdout. A binary can't change its parent\n" +
		"shell's cwd, so wrap it: cd \"$(tk cd)\"  (see README for a fish/bash shim).",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireFzf(); err != nil {
			return err
		}
		var dir string
		if cdCat {
			cat, ok := selectCategory(false)
			if !ok {
				return nil
			}
			dir = st.CategoryDir(cat)
		} else {
			p, ok := selectProject()
			if !ok {
				return nil
			}
			dir = p.Path
		}
		fmt.Println(dir) // stdout only — consumed by the shell shim
		return nil
	},
}

func init() {
	cdCmd.Flags().BoolVarP(&cdProj, "project", "p", false, "cd into a project (default)")
	cdCmd.Flags().BoolVarP(&cdCat, "category", "c", false, "cd into a category")
	rootCmd.AddCommand(cdCmd)
}
