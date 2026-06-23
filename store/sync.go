package store

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/nickhudkins/tk2/model"
)

type SyncReport struct {
	Tasks    int
	IDFixed  int
	Symlinks int
	Orphans  []string
}

// Sync reconciles the active tree: ensures structure exists, makes each task's
// frontmatter id match its filename id (filename is the addressable handle), and
// optionally propagates AGENTS.md symlinks. Location is never reconciled because
// it's never stored — it's the path.
func (s *Store) Sync() (*SyncReport, error) {
	r := &SyncReport{}
	for _, d := range []string{s.InboxPath(), s.ArchivePath(), s.TkPath()} {
		_ = os.MkdirAll(d, 0755)
	}

	err := filepath.WalkDir(s.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != s.Root && skipWalkDir(d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		fid, ok := model.IDFromFilename(d.Name())
		if !ok {
			return nil
		}
		r.Tasks++
		t, perr := model.ParseFile(path)
		if perr != nil {
			r.Orphans = append(r.Orphans, path)
			return nil
		}
		if t.ID != fid {
			t.ID = fid
			if t.SaveTo(path) == nil {
				r.IDFixed++
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if s.Cfg.Sync.SymlinkAgents {
		r.Symlinks, _ = s.propagateAgents()
	}
	return r, nil
}

// propagateAgents creates a relative AGENTS.md symlink in each category/project
// dir pointing at the root AGENTS.md, so an agent cd'd anywhere picks up rules.
func (s *Store) propagateAgents() (int, error) {
	if _, err := os.Stat(s.AgentsPath()); err != nil {
		return 0, nil
	}
	var dirs []string
	cats, _ := s.Categories()
	for _, c := range cats {
		dirs = append(dirs, s.CategoryDir(c))
	}
	projs, _ := s.Projects()
	for _, p := range projs {
		dirs = append(dirs, p.Path)
	}
	count := 0
	for _, dir := range dirs {
		link := filepath.Join(dir, AgentsFile)
		if _, err := os.Lstat(link); err == nil {
			continue
		}
		rel, err := filepath.Rel(dir, s.AgentsPath())
		if err != nil {
			continue
		}
		if os.Symlink(rel, link) == nil {
			count++
		}
	}
	return count, nil
}

// EnsureScaffold sets up a fresh task tree: dirs, AGENTS.md (+ CLAUDE.md
// symlink), goals sample, day template.
func (s *Store) EnsureScaffold() error {
	for _, d := range []string{s.InboxPath(), s.ArchivePath(), s.TkPath()} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}
	if _, err := os.Stat(s.AgentsPath()); os.IsNotExist(err) {
		if err := os.WriteFile(s.AgentsPath(), []byte(defaultAgents), 0644); err != nil {
			return err
		}
	}
	claude := filepath.Join(s.Root, "CLAUDE.md")
	if _, err := os.Lstat(claude); os.IsNotExist(err) {
		_ = os.Symlink(AgentsFile, claude)
	}
	if err := s.EnsureGoals(); err != nil {
		return err
	}
	if s.Cfg.Weeks.Enabled {
		_ = s.EnsureDayTemplate()
	}
	return nil
}

const defaultAgents = `# tk task tree

This directory is a ` + "`tk`" + ` task store. The filesystem is the database.

Tasks are markdown files named ` + "`<slug>.<id>.md`" + ` (id = 3 lowercase
letters) with YAML frontmatter: id, title, status, due, tags, created, updated.

- Top-level folders are **categories**; ` + "`PRJ_*`" + ` folders are **projects**
  (their ` + "`_index.md`" + ` holds project metadata + notes).
- ` + "`inbox/`" + ` is capture, ` + "`archive/`" + ` is done/shelved, ` + "`weeks/`" + ` holds daily notes.
- A task's status is one of: ` + "`todo`, `next`, `now`, `backlog`" + `. Category/project are the
  file's location, never frontmatter.
- ` + "`backlog`" + ` parks tasks outside normal plan/archive pickers; use ` + "`tk backlog`" + ` to promote them.
- Completing a task = moving it to ` + "`archive/`" + `.

Prefer the ` + "`tk`" + ` CLI to add/move/archive tasks; if you edit or move files
directly, run ` + "`tk sync`" + ` afterward.
`
