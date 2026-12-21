package templatecmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/AnishShah1803/jotr/internal/config"
	"github.com/AnishShah1803/jotr/internal/templates"
)

func TestCreateFromSelectedTemplate(t *testing.T) {
	tmpl := &templates.Template{
		Name:       "test",
		Category:   "cat",
		Priority:   1,
		Content:    "# Test",
		TargetPath: "/tmp/test.md",
		Variables:  []templates.Variable{},
		Prompts:    []templates.Prompt{},
	}

	cfg := &config.LoadedConfig{}

	if err := CreateFromSelectedTemplate(context.TODO(), cfg, tmpl); err == nil {
		t.Error("Expected error with nil context, got nil")
	}
}

func TestTemplateCreate_IsDiscoverable(t *testing.T) {
	baseDir := t.TempDir()
	configPath := filepath.Join(t.TempDir(), "config.json")
	configJSON := fmt.Sprintf(`{"paths":{"base_dir":%q,"diary_dir":"Diary","todo_file_path":"todo"},"editor":{"default":"true"}}`, baseDir)
	if err := os.WriteFile(configPath, []byte(configJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx := config.WithConfig(context.Background(), configPath)
	cmd := &cobra.Command{}
	cmd.SetContext(ctx)
	_ = runCreate(cmd, []string{"sample"})

	cfg, err := config.LoadWithContext(ctx, "")
	if err != nil {
		t.Fatalf("LoadWithContext() error = %v", err)
	}

	list, _ := templates.LoadTemplates(cfg)
	for _, tmpl := range list {
		if tmpl.Name == "sample" {
			return
		}
	}
	t.Fatalf("template created by runCreate was not discovered; templates = %d", len(list))
}
