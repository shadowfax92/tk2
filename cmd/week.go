package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var weekCd bool

var weekCmd = &cobra.Command{
	Use:         "week",
	Short:       "Open this week's daily note (--cd to cd into the week)",
	Aliases:     []string{"wk"},
	Annotations: map[string]string{"group": "Organize:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		if !cfg.Weeks.Enabled {
			return fmt.Errorf("weeks are disabled (set [weeks] enabled = true in config)")
		}
		_ = st.EnsureDayTemplate()
		if weekCd {
			fmt.Println(st.WeekDir(time.Now()))
			return nil
		}
		path, err := st.EnsureDay(time.Now())
		if err != nil {
			return err
		}
		return editFile(path)
	},
}

func init() {
	weekCmd.Flags().BoolVar(&weekCd, "cd", false, "Print the week directory (for the cd shim)")
	rootCmd.AddCommand(weekCmd)
}
