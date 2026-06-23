package store

import (
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/nickhudkins/tk2/config"
	"github.com/nickhudkins/tk2/model"
)

// Reserved top-level names. Everything else at the root is a freeform category.
const (
	InboxDir   = "inbox"
	ArchiveDir = "archive"
	WeeksDir   = "weeks"
	TkDir      = ".tk"
	AgentsFile = "AGENTS.md"
	GoalsFile  = "goals.yaml"
)

// Store is the filesystem-as-database. The directory tree is the source of
// truth; nothing about a task's location is duplicated in frontmatter.
type Store struct {
	Root string
	Cfg  *config.Config
}

func New(cfg *config.Config) (*Store, error) {
	if err := os.MkdirAll(cfg.Root, 0755); err != nil {
		return nil, err
	}
	return &Store{Root: cfg.Root, Cfg: cfg}, nil
}

func (s *Store) InboxPath() string   { return filepath.Join(s.Root, InboxDir) }
func (s *Store) ArchivePath() string { return filepath.Join(s.Root, ArchiveDir) }
func (s *Store) WeeksPath() string   { return filepath.Join(s.Root, WeeksDir) }
func (s *Store) TkPath() string      { return filepath.Join(s.Root, TkDir) }
func (s *Store) GoalsPath() string   { return filepath.Join(s.Root, GoalsFile) }
func (s *Store) AgentsPath() string  { return filepath.Join(s.Root, AgentsFile) }

// CategoryDir resolves a category name (or "inbox") to its directory.
func (s *Store) CategoryDir(name string) string {
	return filepath.Join(s.Root, name)
}

// ProjectDir resolves category + project slug to the PRJ_ directory.
func (s *Store) ProjectDir(category, slug string) string {
	return filepath.Join(s.Root, category, model.ProjectDirName(slug))
}

func skipWalkDir(name string) bool {
	switch name {
	case ArchiveDir, WeeksDir, TkDir, ".git":
		return true
	}
	return false
}

// locate derives a task's category and project from its path on disk.
func (s *Store) locate(path string) (category, project string) {
	rel, err := filepath.Rel(s.Root, filepath.Dir(path))
	if err != nil || rel == "." {
		return "", ""
	}
	for _, d := range strings.Split(rel, string(os.PathSeparator)) {
		if slug, ok := model.ProjectSlugFromDir(d); ok {
			project = slug
		} else if category == "" {
			category = d
		}
	}
	return category, project
}

// List walks the active tree (archive/weeks excluded), parsing every task file.
func (s *Store) List(filter func(*model.Task) bool) ([]*model.Task, error) {
	var tasks []*model.Task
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
		if _, ok := model.IDFromFilename(d.Name()); !ok {
			return nil
		}
		t, perr := model.ParseFile(path)
		if perr != nil {
			return nil
		}
		t.Category, t.Project = s.locate(path)
		if filter == nil || filter(t) {
			tasks = append(tasks, t)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	SortTasks(tasks)
	return tasks, nil
}

// SortTasks orders by status (now, next, todo), then nearest due, then id.
func SortTasks(tasks []*model.Task) {
	sort.SliceStable(tasks, func(i, j int) bool {
		a, b := tasks[i], tasks[j]
		if ra, rb := model.StatusRank(a.Status), model.StatusRank(b.Status); ra != rb {
			return ra < rb
		}
		ad, bd := a.HasDue(), b.HasDue()
		if ad != bd {
			return ad
		}
		if ad && bd && a.Due != b.Due {
			return a.Due < b.Due
		}
		return a.ID < b.ID
	})
}

// Resolve finds an active task by its 3-letter id (filename first, frontmatter
// fallback). Ids are unique among active tasks, so this is unambiguous.
func (s *Store) Resolve(id string) (*model.Task, error) {
	tasks, err := s.List(func(t *model.Task) bool {
		fid, _ := model.IDFromFilename(filepath.Base(t.Path))
		return fid == id || t.ID == id
	})
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return nil, fmt.Errorf("task %q not found", id)
	}
	return tasks[0], nil
}

func (s *Store) usedIDs() (map[string]bool, error) {
	used := map[string]bool{}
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
		if id, ok := model.IDFromFilename(d.Name()); ok {
			used[id] = true
		}
		return nil
	})
	return used, err
}

func randID() string {
	b := make([]byte, 3)
	for i := range b {
		b[i] = byte('a' + rand.Intn(26))
	}
	return string(b)
}

func (s *Store) newID() (string, error) {
	used, err := s.usedIDs()
	if err != nil {
		return "", err
	}
	for i := 0; i < 1_000_000; i++ {
		if id := randID(); !used[id] {
			return id, nil
		}
	}
	return "", fmt.Errorf("id space exhausted")
}

// Add creates a task file. destDir "" means inbox.
func (s *Store) Add(title, body, status string, tags []string, due, destDir string) (*model.Task, error) {
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("empty title")
	}
	if status == "" {
		status = model.StatusTodo
	}
	id, err := s.newID()
	if err != nil {
		return nil, err
	}
	if destDir == "" {
		destDir = s.InboxPath()
	}
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, err
	}
	now := time.Now()
	t := &model.Task{ID: id, Title: title, Status: status, Tags: tags, Due: due, Created: now, Updated: now, Body: body}
	t.Path = filepath.Join(destDir, model.TaskFilename(model.Slugify(title), id))
	t.Category, t.Project = s.locate(t.Path)
	return t, t.SaveTo(t.Path)
}

// Import writes a task with explicit timestamps (used by `tk migrate`).
func (s *Store) Import(title, body, status string, tags []string, due string, created, updated time.Time, destDir string) (*model.Task, error) {
	id, err := s.newID()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, err
	}
	t := &model.Task{ID: id, Title: title, Status: status, Tags: tags, Due: due, Created: created, Updated: updated, Body: body}
	t.Path = filepath.Join(destDir, model.TaskFilename(model.Slugify(title), id))
	t.Category, t.Project = s.locate(t.Path)
	return t, t.SaveTo(t.Path)
}

func (s *Store) Save(t *model.Task) error {
	t.Updated = time.Now()
	return t.SaveTo(t.Path)
}

func (s *Store) SetStatus(t *model.Task, status string) error {
	t.Status = status
	return s.Save(t)
}

func (s *Store) Delete(t *model.Task) error {
	return os.Remove(t.Path)
}

// Move relocates a task to destDir, keeping its filename. Location-derived
// fields are recomputed.
func (s *Store) Move(t *model.Task, destDir string) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}
	newPath := filepath.Join(destDir, filepath.Base(t.Path))
	if newPath == t.Path {
		return nil
	}
	if err := os.Rename(t.Path, newPath); err != nil {
		return err
	}
	t.Path = newPath
	t.Category, t.Project = s.locate(newPath)
	return nil
}

// Archive moves a task into archive/<bucket>/<original-location>/, preserving
// the category/project structure in the path. This is the only terminal move
// (done = cancel = shelve).
func (s *Store) Archive(t *model.Task) error {
	relDir, err := filepath.Rel(s.Root, filepath.Dir(t.Path))
	if err != nil || relDir == "." {
		relDir = ""
	}
	destDir := filepath.Join(s.ArchivePath(), s.Cfg.ArchiveSubdir(time.Now()), relDir)
	return s.Move(t, destDir)
}

// Categories lists user categories (freeform top-level dirs; reserved excluded).
func (s *Store) Categories() ([]string, error) {
	entries, err := os.ReadDir(s.Root)
	if err != nil {
		return nil, err
	}
	var cats []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if skipWalkDir(name) || name == InboxDir || strings.HasPrefix(name, ".") {
			continue
		}
		if _, ok := model.ProjectSlugFromDir(name); ok {
			continue
		}
		cats = append(cats, name)
	}
	sort.Strings(cats)
	return cats, nil
}

// EnsureCategory creates (and returns) a category directory. The name is
// slugified so categories stay filesystem-clean.
func (s *Store) EnsureCategory(name string) (string, error) {
	slug := model.Slugify(name)
	if slug == "" {
		return "", fmt.Errorf("invalid category name")
	}
	dir := s.CategoryDir(slug)
	return slug, os.MkdirAll(dir, 0755)
}

// CategoryTaskCount counts active tasks in a category.
func (s *Store) CategoryTaskCount(name string) int {
	tasks, _ := s.List(func(t *model.Task) bool {
		return t.Category == name && model.VisibleByDefault(t.Status)
	})
	return len(tasks)
}

// --- projects ---

func (s *Store) projectIndexPath(dir string) string {
	return filepath.Join(dir, "_index.md")
}

func (s *Store) loadProject(dir, slug string) model.Project {
	idx := s.projectIndexPath(dir)
	if p, err := model.ParseProjectFile(idx); err == nil {
		p.Path = dir
		if p.Slug == "" {
			p.Slug = slug
		}
		if p.Title == "" {
			p.Title = slug
		}
		cat, _ := s.locate(idx)
		p.Category = cat
		return *p
	}
	cat, _ := s.locate(idx)
	return model.Project{Slug: slug, Title: slug, Status: model.ProjectStatusTodo, Path: dir, Category: cat}
}

func (s *Store) Projects() ([]model.Project, error) {
	var projs []model.Project
	err := filepath.WalkDir(s.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if path != s.Root && skipWalkDir(d.Name()) {
			return fs.SkipDir
		}
		if slug, ok := model.ProjectSlugFromDir(d.Name()); ok {
			projs = append(projs, s.loadProject(path, slug))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(projs, func(i, j int) bool { return projs[i].Slug < projs[j].Slug })
	return projs, nil
}

func (s *Store) GetProject(slug string) (*model.Project, error) {
	projs, err := s.Projects()
	if err != nil {
		return nil, err
	}
	for i := range projs {
		if projs[i].Slug == slug {
			return &projs[i], nil
		}
	}
	return nil, fmt.Errorf("project %q not found", slug)
}

// AddProject creates a PRJ_ folder under a category with an _index.md.
func (s *Store) AddProject(category, title, status string) (*model.Project, error) {
	slug := model.Slugify(title)
	if slug == "" {
		return nil, fmt.Errorf("invalid project title")
	}
	if status == "" {
		status = model.ProjectStatusTodo
	}
	if _, err := s.EnsureCategory(category); err != nil {
		return nil, err
	}
	dir := s.ProjectDir(model.Slugify(category), slug)
	if _, err := os.Stat(dir); err == nil {
		return nil, fmt.Errorf("project %q already exists", slug)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	p := &model.Project{Slug: slug, Title: title, Status: status, Path: dir, Category: model.Slugify(category)}
	return p, p.SaveTo(s.projectIndexPath(dir))
}

func (s *Store) SaveProject(p *model.Project) error {
	return p.SaveTo(s.projectIndexPath(p.Path))
}

func (s *Store) ProjectTaskCounts(slug string) (now, next, todo int) {
	tasks, _ := s.List(func(t *model.Task) bool { return t.Project == slug })
	for _, t := range tasks {
		switch t.Status {
		case model.StatusNow:
			now++
		case model.StatusNext:
			next++
		case model.StatusTodo:
			todo++
		}
	}
	return now, next, todo
}

// --- goals ---

func (s *Store) ReadGoals() ([]model.Goal, error) {
	return model.ParseGoals(s.GoalsPath())
}

func (s *Store) EnsureGoals() error {
	if _, err := os.Stat(s.GoalsPath()); err == nil {
		return nil
	}
	sample := "# - title: Ship v1\n#   deadline: 2026-12-31\n#   metric: endpoints\n#   current: 0\n#   target: 10\n"
	return os.WriteFile(s.GoalsPath(), []byte(sample), 0644)
}
