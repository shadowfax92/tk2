package model

import (
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	ProjectStatusTodo = "todo"
	ProjectStatusNext = "next"
	ProjectStatusDone = "done"
)

// ProjectPrefix marks a directory as a project: "PRJ_<slug>".
const ProjectPrefix = "PRJ_"

// Project metadata lives in the project folder's _index.md frontmatter, so it
// travels with the folder (including into the archive).
type Project struct {
	Slug   string `yaml:"project"`
	Title  string `yaml:"title"`
	Status string `yaml:"status"`

	Path     string `yaml:"-"` // the PRJ_ directory
	Category string `yaml:"-"`
	Body     string `yaml:"-"`
}

func (p *Project) IsActive() bool {
	return p.Status == ProjectStatusTodo || p.Status == ProjectStatusNext
}

func ParseProjectFile(path string) (*Project, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fm, body, err := splitFrontmatter(data)
	if err != nil {
		return nil, err
	}
	var p Project
	if err := yaml.Unmarshal([]byte(fm), &p); err != nil {
		return nil, err
	}
	p.Body = body
	if p.Status == "" {
		p.Status = ProjectStatusTodo
	}
	return &p, nil
}

func (p *Project) Serialize() ([]byte, error) {
	type fmProject struct {
		Slug   string `yaml:"project"`
		Title  string `yaml:"title"`
		Status string `yaml:"status"`
	}
	fm, err := yaml.Marshal(fmProject{p.Slug, p.Title, p.Status})
	if err != nil {
		return nil, err
	}
	return buildDoc(fm, p.Body), nil
}

func (p *Project) SaveTo(path string) error {
	data, err := p.Serialize()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func ProjectDirName(slug string) string { return ProjectPrefix + slug }

// ProjectSlugFromDir returns the slug for a "PRJ_xxx" directory name.
func ProjectSlugFromDir(name string) (string, bool) {
	if strings.HasPrefix(name, ProjectPrefix) {
		return strings.TrimPrefix(name, ProjectPrefix), true
	}
	return "", false
}
