package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/AnishShah1803/jotr/internal/config"
	"github.com/AnishShah1803/jotr/internal/constants"
	"github.com/AnishShah1803/jotr/internal/notes"
	"github.com/AnishShah1803/jotr/internal/utils"
)

var (
	graphOutput string
	graphFormat string
)

// GraphCmd is the command for generating relationship graphs.
var GraphCmd = &cobra.Command{
	Use:   "graph",
	Short: "Generate relationship graph",
	Long: `Generate a visual graph of note relationships.
	
Requires graphviz (dot) to be installed.

Examples:
  jotr graph                        # Generate graph.png
  jotr graph --output notes.png     # Custom output
  jotr graph --format svg           # SVG format`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadWithContext(cmd.Context(), "")
		if err != nil {
			return err
		}

		return generateGraph(cmd.Context(), cfg)
	},
}

func init() {
	GraphCmd.Flags().StringVar(&graphOutput, "output", "graph.png", "Output file (relative to base directory)")
	GraphCmd.Flags().StringVar(&graphFormat, "format", "png", "Output format passed to graphviz (png, svg, pdf, ...)")
}

func generateGraph(ctx context.Context, cfg *config.LoadedConfig) error {
	// Check if graphviz is installed
	if _, err := exec.LookPath("dot"); err != nil {
		return fmt.Errorf("graphviz (dot) is not installed\nInstall with: brew install graphviz")
	}

	// Find all notes
	allNotes, err := notes.FindNotes(ctx, cfg.Paths.BaseDir)
	if err != nil {
		return err
	}

	fmt.Printf("Analyzing %d notes...\n", len(allNotes))

	// Build graph data
	type Link struct {
		from string
		to   string
	}

	links := []Link{}
	linkRe := regexp.MustCompile(`\[\[([^\]]+)\]\]`)

	for _, notePath := range allNotes {
		content, err := os.ReadFile(notePath)
		if err != nil {
			continue
		}

		fromNote := filepath.Base(notePath)
		fromNote = strings.TrimSuffix(fromNote, ".md")

		matches := linkRe.FindAllStringSubmatch(string(content), -1)
		for _, match := range matches {
			if len(match) > 1 {
				toNote := match[1]
				links = append(links, Link{from: fromNote, to: toNote})
			}
		}
	}

	if len(links) == 0 {
		return fmt.Errorf("no links found between notes")
	}

	fmt.Printf("Found %d links\n", len(links))

	// Generate DOT file
	dotContent := "digraph notes {\n"
	dotContent += "  rankdir=LR;\n"
	dotContent += "  node [shape=box, style=rounded];\n"
	dotContent += "  edge [color=gray];\n\n"

	// Add nodes
	nodeSet := make(map[string]bool)
	for _, link := range links {
		nodeSet[link.from] = true
		nodeSet[link.to] = true
	}

	for node := range nodeSet {
		label := node
		if runes := []rune(label); len(runes) > 30 {
			label = string(runes[:27]) + "..."
		}

		dotContent += fmt.Sprintf("  %s [label=%s];\n", dotQuote(node), dotQuote(label))
	}

	dotContent += "\n"

	// Add edges
	for _, link := range links {
		dotContent += fmt.Sprintf("  %s -> %s;\n", dotQuote(link.from), dotQuote(link.to))
	}

	dotContent += "}\n"

	// Write DOT file
	dotFile := filepath.Join(cfg.Paths.BaseDir, ".graph.dot")
	if err := os.WriteFile(dotFile, []byte(dotContent), constants.FilePerm0644); err != nil {
		return fmt.Errorf("failed to write DOT file: %w", err)
	}
	defer func() {
		if err := os.Remove(dotFile); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove temporary DOT file: %v\n", err)
		}
	}()

	// Generate graph image
	outputPath := graphOutput
	if !filepath.IsAbs(outputPath) {
		outputPath = filepath.Join(cfg.Paths.BaseDir, outputPath)
	}

	dotCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(dotCtx, "dot", "-T"+graphFormat, "-o", outputPath, dotFile)
	if output, err := cmd.CombinedOutput(); err != nil {
		if dotCtx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("graphviz timed out after 60s (graph may be too large)")
		}
		return fmt.Errorf("failed to generate graph: %w\n%s", err, output)
	}

	fmt.Printf("✓ Graph generated: %s\n", outputPath)
	fmt.Printf("  %d nodes, %d links\n", len(nodeSet), len(links))

	// Try to open the graph
	openGraph(outputPath)

	return nil
}

func openGraph(path string) {
	// Try to open the graph with default viewer
	var cmd *exec.Cmd

	switch {
	case utils.FileExists("/usr/bin/open"): // macOS
		cmd = exec.Command("open", path)
	case utils.FileExists("/usr/bin/xdg-open"): // Linux
		cmd = exec.Command("xdg-open", path)
	default:
		fmt.Println("  (Open the file manually to view)")
		return
	}

	if err := cmd.Start(); err == nil {
		fmt.Println("  Opening graph...")
	}
}

// dotQuote returns name as a quoted DOT identifier. Quoting lets any note name
// be used directly, including names that are DOT keywords (node, edge, graph)
// or contain punctuation, and keeps distinct names from colliding.
func dotQuote(name string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(name)
	return `"` + escaped + `"`
}
