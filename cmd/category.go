package cmd

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/nickhudkins/tk2/store"
	"github.com/spf13/cobra"
)

var catCmd = &cobra.Command{
	Use:         "cat",
	Short:       "List categories with task counts",
	Aliases:     []string{"category", "cats"},
	Annotations: map[string]string{"group": "Organize:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		cats, err := st.Categories()
		if err != nil {
			return err
		}
		dim := color.New(color.Faint)
		bold := color.New(color.Bold)
		fmt.Printf("  %-18s %s\n", bold.Sprint(store.InboxDir), dim.Sprintf("(%d)", st.CategoryTaskCount(store.InboxDir)))
		if len(cats) == 0 {
			dim.Println("  no categories yet — `tk cat new \"Name\"` or `tk add -c`")
			return nil
		}
		for _, c := range cats {
			fmt.Printf("  %-18s %s\n", c, dim.Sprintf("(%d)", st.CategoryTaskCount(c)))
		}
		return nil
	},
}

var catNewCmd = &cobra.Command{
	Use:   "new [name...]",
	Short: "Create a category",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		slug, err := st.EnsureCategory(strings.Join(args, " "))
		if err != nil {
			return err
		}
		fmt.Printf("Created category %s/\n", slug)
		return nil
	},
}

func init() {
	catCmd.AddCommand(catNewCmd)
	rootCmd.AddCommand(catCmd)
}
