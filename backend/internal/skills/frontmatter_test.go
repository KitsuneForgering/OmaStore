package skills_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestBundledSkillFrontmatter(t *testing.T) {
	const skillsDir = "../../../skills"
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "omastore-") {
			continue
		}
		count++
		t.Run(entry.Name(), func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(skillsDir, entry.Name(), "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(content, []byte("---\n")) {
				t.Fatal("missing opening YAML frontmatter delimiter")
			}
			front, _, ok := bytes.Cut(content[len("---\n"):], []byte("\n---\n"))
			if !ok {
				t.Fatal("missing closing YAML frontmatter delimiter")
			}
			var metadata struct {
				Name        string `yaml:"name"`
				Description string `yaml:"description"`
			}
			if err := yaml.Unmarshal(front, &metadata); err != nil {
				t.Fatalf("invalid YAML frontmatter: %v", err)
			}
			if metadata.Name != entry.Name() {
				t.Errorf("name = %q, want %q", metadata.Name, entry.Name())
			}
			if strings.TrimSpace(metadata.Description) == "" {
				t.Error("description is empty")
			}
		})
	}
	if count == 0 {
		t.Fatal("no bundled skills found")
	}
}
