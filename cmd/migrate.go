package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/nickhudkins/tk2/model"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	migrateFrom string
	migrateDry  bool
)

var migrateCmd = &cobra.Command{
	Use:         "migrate",
	Short:       "Import tasks from an old tk (flat NNN.md) tree",
	Annotations: map[string]string{"group": "Organize:"},
	RunE: func(cmd *cobra.Command, args []string) error {
		if migrateFrom == "" {
			return fmt.Errorf("--from <old-tk-root> is required")
		}
		return runMigrate(migrateFrom, migrateDry)
	},
}

// oldTask mirrors the legacy tk frontmatter (id was an int, plus priority — both
// dropped on import).
type oldTask struct {
	Title   string    `yaml:"title"`
	Status  string    `yaml:"status"`
	Tags    []string  `yaml:"tags"`
	Due     string    `yaml:"due"`
	Project string    `yaml:"project"`
	Created time.Time `yaml:"created"`
	Updated time.Time `yaml:"updated"`
}

type oldProject struct {
	Slug   string `yaml:"slug"`
	Title  string `yaml:"title"`
	Status string `yaml:"status"`
}

const importCategory = "imported"

func runMigrate(from string, dry bool) error {
	from = expandPath(from)
	projects := readOldProjects(filepath.Join(from, ".projects.yaml"))

	entries, err := os.ReadDir(from)
	if err != nil {
		return fmt.Errorf("read old root: %w", err)
	}
	var files []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".md") {
			continue
		}
		if _, err := strconv.Atoi(strings.TrimSuffix(name, ".md")); err == nil {
			files = append(files, name)
		}
	}
	sort.Strings(files)

	imported, archived := 0, 0
	seenProjects := map[string]bool{}
	for _, name := range files {
		ot, body, err := parseOld(filepath.Join(from, name))
		if err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", name, err)
			continue
		}
		status, isArchived := mapOldStatus(ot.Status)

		relDir := importCategory
		if ot.Project != "" {
			relDir = filepath.Join(importCategory, model.ProjectDirName(ot.Project))
		}
		destDir := filepath.Join(st.Root, relDir)
		if isArchived {
			when := ot.Created
			if when.IsZero() {
				when = time.Now()
			}
			destDir = filepath.Join(st.ArchivePath(), cfg.ArchiveSubdir(when), relDir)
		}

		if dry {
			fmt.Printf("would import %-40s → %s [%s]\n", ot.Title, relName(st.Root, destDir), status)
		} else {
			if ot.Project != "" && !seenProjects[ot.Project] {
				ensureImportedProject(ot.Project, projects[ot.Project])
				seenProjects[ot.Project] = true
			}
			created := ot.Created
			if created.IsZero() {
				created = time.Now()
			}
			updated := ot.Updated
			if updated.IsZero() {
				updated = created
			}
			if _, err := st.Import(ot.Title, body, status, ot.Tags, ot.Due, created, updated, destDir); err != nil {
				fmt.Fprintf(os.Stderr, "skip %s: %v\n", name, err)
				continue
			}
		}
		if isArchived {
			archived++
		} else {
			imported++
		}
	}

	migrateGoals(filepath.Join(from, ".goals.yaml"), dry)

	if dry {
		fmt.Printf("\nDry run: %d active + %d archived task(s) would be imported. Re-run without --dry-run.\n", imported, archived)
	} else {
		fmt.Printf("Imported %d active + %d archived task(s) into %s/\n", imported, archived, importCategory)
	}
	return nil
}

func mapOldStatus(old string) (status string, archived bool) {
	switch old {
	case model.StatusBacklog:
		return model.StatusBacklog, false
	case model.StatusNext:
		return model.StatusNext, false
	case model.StatusNow:
		return model.StatusNow, false
	case "done", "archived":
		return model.StatusTodo, true
	default: // inbox, todo, active
		return model.StatusTodo, false
	}
}

func ensureImportedProject(slug string, meta oldProject) {
	dir := st.ProjectDir(importCategory, slug)
	idx := filepath.Join(dir, "_index.md")
	if _, err := os.Stat(idx); err == nil {
		return
	}
	title := meta.Title
	if title == "" {
		title = slug
	}
	status := model.ProjectStatusTodo
	switch meta.Status {
	case model.ProjectStatusNext:
		status = model.ProjectStatusNext
	case "done", "archived":
		status = model.ProjectStatusDone
	}
	_ = os.MkdirAll(dir, 0755)
	p := &model.Project{Slug: slug, Title: title, Status: status}
	_ = p.SaveTo(idx)
}

func readOldProjects(path string) map[string]oldProject {
	out := map[string]oldProject{}
	data, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	var ps []oldProject
	if yaml.Unmarshal(data, &ps) == nil {
		for _, p := range ps {
			out[p.Slug] = p
		}
	}
	return out
}

func migrateGoals(path string, dry bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if existing, _ := st.ReadGoals(); len(existing) > 0 {
		return
	}
	if dry {
		fmt.Println("would copy goals.yaml")
		return
	}
	_ = os.WriteFile(st.GoalsPath(), data, 0644)
}

// parseOld reads a legacy frontmatter file.
func parseOld(path string) (oldTask, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return oldTask{}, "", err
	}
	content := string(data)
	if !strings.HasPrefix(content, "---\n") {
		return oldTask{}, "", fmt.Errorf("missing frontmatter")
	}
	end := strings.Index(content[4:], "\n---")
	if end == -1 {
		return oldTask{}, "", fmt.Errorf("unclosed frontmatter")
	}
	var ot oldTask
	if err := yaml.Unmarshal([]byte(content[4:4+end]), &ot); err != nil {
		return oldTask{}, "", err
	}
	body := strings.TrimPrefix(content[4+end+4:], "\n")
	return ot, body, nil
}

func relName(root, dir string) string {
	if r, err := filepath.Rel(root, dir); err == nil {
		return r
	}
	return dir
}

func expandPath(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func init() {
	migrateCmd.Flags().StringVar(&migrateFrom, "from", "", "Old tk root directory (flat NNN.md files)")
	migrateCmd.Flags().BoolVar(&migrateDry, "dry-run", false, "Preview without writing")
	rootCmd.AddCommand(migrateCmd)
}
