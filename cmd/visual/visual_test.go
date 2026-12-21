package cmd

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/AnishShah1803/jotr/internal/config"
	"github.com/AnishShah1803/jotr/internal/notes"
)

func createTestVisualConfig(t *testing.T, tmpDir string) *config.LoadedConfig {
	t.Helper()

	cfg := &config.LoadedConfig{
		Config: config.Config{},
	}
	cfg.Paths.BaseDir = tmpDir
	cfg.Paths.DiaryDir = "Diary"
	cfg.Format.CaptureSection = "Captured"
	cfg.Format.DailyNotePattern = "{year}-{month}-{day}-{weekday}"
	cfg.Format.DailyNoteDirPattern = "{year}/{month}"
	cfg.DiaryPath = filepath.Join(tmpDir, "Diary")

	return cfg
}

func TestShowStreak_Empty(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "jotr-streak-test-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	cfg := createTestVisualConfig(t, tmpDir)
	cfg.Streaks.IncludeWeekends = true

	err = ShowStreak(cfg)
	if err != nil {
		t.Errorf("ShowStreak should not error: %v", err)
	}
}

func TestShowStreak_WithNotes(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "jotr-streak-test-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	cfg := createTestVisualConfig(t, tmpDir)
	cfg.Streaks.IncludeWeekends = true

	ctx := context.Background()
	today := time.Now()
	yesterday := today.AddDate(0, 0, -1)

	yesterdayPath := notes.BuildDailyNotePath(cfg.DiaryPath, yesterday)
	if err := notes.WriteNote(ctx, yesterdayPath, "# Yesterday\n"); err != nil {
		t.Fatalf("Failed to create yesterday note: %v", err)
	}

	err = ShowStreak(cfg)
	if err != nil {
		t.Errorf("ShowStreak should not error: %v", err)
	}
}

func TestShowStreak_WeekendsExcluded(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "jotr-streak-test-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	cfg := createTestVisualConfig(t, tmpDir)
	cfg.Streaks.IncludeWeekends = false

	err = ShowStreak(cfg)
	if err != nil {
		t.Errorf("ShowStreak should not error: %v", err)
	}
}

func TestShowCalendar(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "jotr-calendar-test-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	cfg := createTestVisualConfig(t, tmpDir)

	err = showCalendar(cfg)
	if err != nil {
		t.Errorf("showCalendar should not error: %v", err)
	}
}

func TestShowCalendar_WithNotes(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "jotr-calendar-test-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	cfg := createTestVisualConfig(t, tmpDir)

	ctx := context.Background()
	today := time.Now()

	todayPath := notes.BuildDailyNotePath(cfg.DiaryPath, today)
	if err := notes.WriteNote(ctx, todayPath, "# Today\n"); err != nil {
		t.Fatalf("Failed to create today note: %v", err)
	}

	err = showCalendar(cfg)
	if err != nil {
		t.Errorf("showCalendar should not error: %v", err)
	}
}

func TestDotQuote(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple", `"simple"`},
		{"with spaces", `"with spaces"`},
		{"node", `"node"`},
		{`say "hi"`, `"say \"hi\""`},
		{`back\slash`, `"back\\slash"`},
	}

	for _, tt := range tests {
		if got := dotQuote(tt.input); got != tt.expected {
			t.Errorf("dotQuote(%q) = %s, want %s", tt.input, got, tt.expected)
		}
	}
}

func TestGenerateGraph_NoLinks(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "jotr-graph-test-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	cfg := createTestVisualConfig(t, tmpDir)

	err = generateGraph(context.Background(), cfg)
	if err == nil {
		t.Error("generateGraph should error when no links found or graphviz missing")
	}
}

func TestGenerateGraph_WithLinks(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "jotr-graph-test-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	cfg := createTestVisualConfig(t, tmpDir)

	ctx := context.Background()
	note1Path := filepath.Join(tmpDir, "Note1.md")
	note2Path := filepath.Join(tmpDir, "Note2.md")

	_ = notes.WriteNote(ctx, note1Path, "# Note 1\nSee [[Note2]] for more.\n")
	_ = notes.WriteNote(ctx, note2Path, "# Note 2\nBack to [[Note1]].\n")

	graphOutput = "test_graph.png"
	graphFormat = "png"

	err = generateGraph(context.Background(), cfg)
	if err != nil && !strings.Contains(err.Error(), "graphviz") {
		t.Errorf("generateGraph should not error with links (unless graphviz missing): %v", err)
	}
}

func TestGenerateGraph_WritesOutputFileWithFakeDot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake dot shim is a POSIX shell script")
	}

	tmpDir := t.TempDir()
	binDir := t.TempDir()
	fakeDot := "#!/bin/sh\nwhile [ $# -gt 0 ]; do if [ \"$1\" = \"-o\" ]; then printf fake > \"$2\"; fi; shift; done\n"
	if err := os.WriteFile(filepath.Join(binDir, "dot"), []byte(fakeDot), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	cfg := createTestVisualConfig(t, tmpDir)
	if err := os.WriteFile(filepath.Join(tmpDir, "Note1.md"), []byte("See [[Note2]].\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	graphOutput = "out.png"
	graphFormat = "png"
	if err := generateGraph(context.Background(), cfg); err != nil {
		t.Fatalf("generateGraph() error = %v", err)
	}

	info, err := os.Stat(filepath.Join(tmpDir, "out.png"))
	if err != nil {
		t.Fatalf("expected output file: %v", err)
	}
	if info.IsDir() {
		t.Fatal("output path is a directory, expected a file")
	}
}

func TestOpenGraph_NoViewer(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "jotr-graph-test-")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	graphPath := filepath.Join(tmpDir, "nonexistent.png")
	openGraph(graphPath)
}

func TestGraphFlagsRegistered(t *testing.T) {
	for _, name := range []string{"output", "format"} {
		if GraphCmd.Flags().Lookup(name) == nil {
			t.Errorf("graph must register a --%s flag", name)
		}
	}
}
