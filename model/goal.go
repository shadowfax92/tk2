package model

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Goal is a tracked deadline with optional measurable progress. Goals are global
// and few, so they live in a single goals.yaml at the root.
type Goal struct {
	Title    string `yaml:"title"`
	Deadline string `yaml:"deadline"`
	Metric   string `yaml:"metric,omitempty"`
	Current  int    `yaml:"current,omitempty"`
	Target   int    `yaml:"target,omitempty"`
}

func (g *Goal) HasMetric() bool { return g.Metric != "" && g.Target > 0 }

func (g *Goal) DeadlineTime() (time.Time, error) { return time.Parse("2006-01-02", g.Deadline) }

func (g *Goal) DaysLeft() int {
	d, err := g.DeadlineTime()
	if err != nil {
		return 0
	}
	now := time.Now().Truncate(24 * time.Hour)
	d = d.Truncate(24 * time.Hour)
	return int(d.Sub(now).Hours() / 24)
}

func ParseGoals(path string) ([]Goal, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var goals []Goal
	if err := yaml.Unmarshal(data, &goals); err != nil {
		return nil, err
	}
	return goals, nil
}
