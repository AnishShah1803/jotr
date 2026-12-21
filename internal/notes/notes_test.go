package notes

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AnishShah1803/jotr/internal/config"
	"github.com/AnishShah1803/jotr/internal/testhelpers"
)

func TestCreateNote(t *testing.T) {
	fs := testhelpers.NewTestFS(t)
	defer fs.Cleanup()

	configHelper := testhelpers.NewConfigHelper(fs)
	configHelper.CreateBasicConfig(t)

	configPath := filepath.Join(fs.BaseDir, ".config", "jotr", "config.json")
	_ = os.Setenv("JOTR_CONFIG", configPath)

	notePath := "test-note.md"
	content := "# Test Note\n\nThis is a test note."
	ctx := context.Background()

	err := CreateNote(ctx, filepath.Join(fs.BaseDir, notePath), content)
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	fs.AssertFileExists(t, notePath)
	fs.AssertFileContains(t, notePath, content)
}

func TestCreateNoteDirectory(t *testing.T) {
	fs := testhelpers.NewTestFS(t)
	defer fs.Cleanup()

	configHelper := testhelpers.NewConfigHelper(fs)
	configHelper.CreateBasicConfig(t)

	configPath := filepath.Join(fs.BaseDir, ".config", "jotr", "config.json")
	_ = os.Setenv("JOTR_CONFIG", configPath)

	ctx := context.Background()

	err := CreateNote(ctx, filepath.Join(fs.BaseDir, "subdir", "note.md"), "# Note")
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	fs.AssertFileExists(t, filepath.Join("subdir", "note.md"))
}

func TestGetDailyNotePath(t *testing.T) {
	fs := testhelpers.NewTestFS(t)
	defer fs.Cleanup()

	configHelper := testhelpers.NewConfigHelper(fs)
	configHelper.CreateBasicConfig(t)

	configPath := filepath.Join(fs.BaseDir, ".config", "jotr", "config.json")
	_ = os.Setenv("JOTR_CONFIG", configPath)

	now := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)

	path, err := GetDailyNotePath(now)
	if err != nil {
		t.Fatalf("GetDailyNotePath() error = %v", err)
	}

	expected := filepath.Join(fs.BaseDir, "diary", "2026", "01-Jan", "2026-01-15-Thu.md")
	if path != expected {
		t.Errorf("GetDailyNotePath() = %q; want %q", path, expected)
	}
}

func TestGetNotesByPattern(t *testing.T) {
	fs := testhelpers.NewTestFS(t)
	defer fs.Cleanup()

	configHelper := testhelpers.NewConfigHelper(fs)
	configHelper.CreateBasicConfig(t)

	configPath := filepath.Join(fs.BaseDir, ".config", "jotr", "config.json")
	_ = os.Setenv("JOTR_CONFIG", configPath)

	fs.WriteFile(t, "note1.md", "# Note 1")
	fs.WriteFile(t, "note2.md", "# Note 2")
	fs.WriteFile(t, "other.txt", "Not a note")

	ctx := context.Background()

	notes, err := GetNotesByPattern(ctx, "*.md")
	if err != nil {
		t.Fatalf("GetNotesByPattern() error = %v", err)
	}

	if len(notes) != 2 {
		t.Errorf("GetNotesByPattern() returned %d notes; want 2", len(notes))
	}
}

func TestGetNotesByTag(t *testing.T) {
	fs := testhelpers.NewTestFS(t)
	defer fs.Cleanup()

	configHelper := testhelpers.NewConfigHelper(fs)
	configHelper.CreateBasicConfig(t)

	configPath := filepath.Join(fs.BaseDir, ".config", "jotr", "config.json")
	_ = os.Setenv("JOTR_CONFIG", configPath)

	fs.WriteFile(t, "work.md", "# Work\nTags: #work #project")
	fs.WriteFile(t, "personal.md", "# Personal\nTags: #personal")
	fs.WriteFile(t, "idea.md", "# Idea\nTags: #work #idea")

	ctx := context.Background()

	workNotes, err := GetNotesByTag(ctx, "work", 0)
	if err != nil {
		t.Fatalf("GetNotesByTag('work') error = %v", err)
	}

	if len(workNotes) != 2 {
		t.Errorf("GetNotesByTag('work') returned %d notes; want 2", len(workNotes))
	}
}

func TestUpdateLinks(t *testing.T) {
	fs := testhelpers.NewTestFS(t)
	defer fs.Cleanup()

	configHelper := testhelpers.NewConfigHelper(fs)
	configHelper.CreateBasicConfig(t)

	configPath := filepath.Join(fs.BaseDir, ".config", "jotr", "config.json")
	_ = os.Setenv("JOTR_CONFIG", configPath)

	fs.WriteFile(t, "note1.md", "# Note 1\nLink to [[note2]]")
	fs.WriteFile(t, "note2.md", "# Note 2")

	ctx := context.Background()

	err := UpdateLinks(ctx)
	if err != nil {
		t.Fatalf("UpdateLinks() error = %v", err)
	}

	content := fs.ReadFile(t, "note1.md")
	if !contains(content, "[[note2|Note 2]]") {
		t.Error("UpdateLinks() did not update link properly")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr) >= 0
}

func findSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true

		for j := 0; j < len(substr); j++ {
			if i+j >= len(s) || s[i+j] != substr[j] {
				match = false
				break
			}
		}

		if match {
			return i
		}
	}

	return -1
}

func TestEnsureDailyNote_Idempotent(t *testing.T) {
	fs := testhelpers.NewTestFS(t)
	cfg := &config.LoadedConfig{}
	cfg.DiaryPath = fs.BaseDir
	cfg.Format.DailyNoteSections = []string{"Notes", "Tasks"}

	date := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)

	notePath, created, err := EnsureDailyNote(context.Background(), cfg, date)
	if err != nil {
		t.Fatalf("EnsureDailyNote() error = %v", err)
	}
	if !created {
		t.Fatal("expected created = true on first call")
	}

	if err := os.WriteFile(notePath, []byte("custom content\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	notePath2, created2, err := EnsureDailyNote(context.Background(), cfg, date)
	if err != nil {
		t.Fatalf("second EnsureDailyNote() error = %v", err)
	}
	if created2 {
		t.Fatal("expected created = false when daily note already exists")
	}
	if notePath2 != notePath {
		t.Errorf("notePath2 = %q, want %q", notePath2, notePath)
	}

	data, err := os.ReadFile(notePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "custom content\n" {
		t.Errorf("existing note was overwritten, got %q", string(data))
	}
}

func TestFindNotes_SkipsHiddenDirs(t *testing.T) {
	base := t.TempDir()
	for _, dir := range []string{"work", ".git", ".obsidian", ".trash"} {
		if err := os.MkdirAll(filepath.Join(base, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"root.md", "work/note.md", ".git/README.md", ".obsidian/workspace.md", ".trash/old.md"} {
		if err := os.WriteFile(filepath.Join(base, f), []byte("# Note\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	found, err := FindNotes(context.Background(), base)
	if err != nil {
		t.Fatalf("FindNotes() error = %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("FindNotes() found %d notes (%v), want 2", len(found), found)
	}
}
