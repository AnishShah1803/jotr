package cmd

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/AnishShah1803/jotr/internal/config"
)

func TestReadPositionalName(t *testing.T) {
	baseDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(baseDir, "Alpha.md"), []byte("# Alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	configPath := filepath.Join(t.TempDir(), "config.json")
	configJSON, err := json.Marshal(map[string]any{
		"paths":  map[string]any{"base_dir": baseDir, "diary_dir": "Diary", "todo_file_path": "todo"},
		"editor": map[string]any{"default": "true"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, configJSON, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := &cobra.Command{}
	cmd.Flags().String("file", "", "")
	cmd.Flags().String("path", "", "")
	cmd.Flags().Int("lines", 0, "")
	cmd.Flags().String("format", "pretty", "")
	cmd.SetContext(config.WithConfig(context.Background(), configPath))

	if err := ReadCmd.RunE(cmd, []string{"Alpha"}); err != nil {
		t.Fatalf("read with positional name error = %v", err)
	}
}
