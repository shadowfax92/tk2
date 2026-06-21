package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/nickhudkins/tk2/store"
	"github.com/spf13/cobra"
)

var focusFor string

var focusCmd = &cobra.Command{
	Use:         "focus",
	Short:       "Scope the dashboard to chosen categories/projects (resets daily)",
	Aliases:     []string{"f"},
	Annotations: map[string]string{"group": "Organize:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireFzf(); err != nil {
			return err
		}
		cats, _ := st.Categories()
		projs, _ := st.Projects()
		var b strings.Builder
		for _, c := range cats {
			fmt.Fprintf(&b, "cat\t%s\t%s  (category)\n", c, c)
		}
		for _, p := range projs {
			if p.IsActive() {
				fmt.Fprintf(&b, "proj\t%s\t%s ‹%s›  (project)\n", p.Slug, p.Title, p.Category)
			}
		}
		if b.Len() == 0 {
			fmt.Fprintln(os.Stderr, "Nothing to focus on yet — create a category or project first.")
			return nil
		}
		lines, ok := fzfSelect(strings.TrimRight(b.String(), "\n"), true,
			"--with-nth", "3..", "--delimiter", "\t",
			"--header", "focus — tab to multi-select categories/projects")
		if !ok {
			return nil
		}
		var fcats, fprojs []string
		for _, l := range lines {
			f := strings.SplitN(l, "\t", 3)
			if len(f) < 2 {
				continue
			}
			switch f[0] {
			case "cat":
				fcats = append(fcats, f[1])
			case "proj":
				fprojs = append(fprojs, f[1])
			}
		}
		if len(fcats) == 0 && len(fprojs) == 0 {
			return nil
		}
		timeout, err := resolveFocusTimeout()
		if err != nil {
			return err
		}
		f, err := st.SetFocus(fcats, fprojs, timeout)
		if err != nil {
			return err
		}
		printFocus(f)
		return nil
	},
}

func resolveFocusTimeout() (time.Duration, error) {
	if focusFor != "" {
		d, err := time.ParseDuration(focusFor)
		if err != nil {
			return 0, fmt.Errorf("invalid --for %q (use forms like 3h, 90m)", focusFor)
		}
		return d, nil
	}
	if d, ok := cfg.FocusTimeout(); ok {
		return d, nil
	}
	return 0, nil
}

func printFocus(f *store.Focus) {
	color.New(color.FgHiMagenta, color.Bold).Printf("🎯 Focus: %s", f.Label())
	if rem := f.Remaining(); rem > 0 {
		color.New(color.Faint).Printf("   (%s left)", humanDur(rem))
	} else {
		color.New(color.Faint).Print("   (resets end of day)")
	}
	fmt.Println()
}

var focusClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear the active focus",
	RunE: func(cmd *cobra.Command, args []string) error {
		_ = st.ClearFocus()
		fmt.Println("Focus cleared.")
		return nil
	},
}

var focusStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the current focus",
	RunE: func(cmd *cobra.Command, args []string) error {
		f := st.ReadFocus()
		if f == nil {
			fmt.Println("No active focus.")
			return nil
		}
		printFocus(f)
		return nil
	},
}

func init() {
	focusCmd.Flags().StringVar(&focusFor, "for", "", "Focus window, e.g. 3h or 90m (default: resets end of day)")
	focusCmd.AddCommand(focusClearCmd, focusStatusCmd)
	rootCmd.AddCommand(focusCmd)
}
