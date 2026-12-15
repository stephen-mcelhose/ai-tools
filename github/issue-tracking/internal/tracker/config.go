package tracker

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds generic, repo-agnostic configuration for issue tracking.
type Config struct {
	Repo           string            `yaml:"repo" json:"repo"`
	Source         string            `yaml:"source,omitempty" json:"source,omitempty"`
	Environment    string            `yaml:"environment,omitempty" json:"environment,omitempty"`
	LabelPrefix    string            `yaml:"label_prefix,omitempty" json:"label_prefix,omitempty"`
	Labels         []string          `yaml:"labels,omitempty" json:"labels,omitempty"`
	TitlePrefix    string            `yaml:"title_prefix,omitempty" json:"title_prefix,omitempty"`
	TemplateFile   string            `yaml:"template_file,omitempty" json:"template_file,omitempty"`
	SemanticSearch bool              `yaml:"semantic_search,omitempty" json:"semantic_search,omitempty"`
	SemanticLimit  int               `yaml:"semantic_limit,omitempty" json:"semantic_limit,omitempty"`
	CommentOnHit   bool              `yaml:"comment_on_hit,omitempty" json:"comment_on_hit,omitempty"`
	DryRun         bool              `yaml:"dry_run,omitempty" json:"dry_run,omitempty"`
	DefaultSlots   map[string]string `yaml:"default_slots,omitempty" json:"default_slots,omitempty"`
	Project        *ProjectConfig    `yaml:"project,omitempty" json:"project,omitempty"`
}

// ProjectConfig optionally decorates newly filed issues in a GitHub Project v2.
type ProjectConfig struct {
	Owner  string               `yaml:"owner" json:"owner"`
	Number int                  `yaml:"number" json:"number"`
	Fields []ProjectFieldConfig `yaml:"fields,omitempty" json:"fields,omitempty"`
}

// ProjectFieldConfig sets one field value on a Project v2 item via gh project item-edit.
// Type may be "" / "single_select" (default: --field / --value), "text", "number", or "date".
type ProjectFieldConfig struct {
	Name  string `yaml:"name" json:"name"`
	Value string `yaml:"value" json:"value"`
	Type  string `yaml:"type,omitempty" json:"type,omitempty"`
}

// LoadConfig reads a YAML config file from path.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}
	return cfg, nil
}
