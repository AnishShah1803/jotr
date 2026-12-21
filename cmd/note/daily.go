package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/AnishShah1803/jotr/internal/config"
	"github.com/AnishShah1803/jotr/internal/notes"
	"github.com/AnishShah1803/jotr/internal/options"
)

var dateOption = options.NewDateOption()
var outputOption = options.NewOutputOption()

func init() {
	dateOption.AddFlags(DailyCmd)
	outputOption.AddFlags(DailyCmd)
}

var DailyCmd = &cobra.Command{
	Use:     "daily",
	Short:   "Create or open daily note",
	Long:    `Create or open today's daily note.`,
	Aliases: []string{"d"},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadWithContext(cmd.Context(), "")
		if err != nil {
			return err
		}

		if err := dateOption.SetTargetDate(); err != nil {
			return err
		}
		opt := ensureDailyContentDate(&dateOption)

		if len(args) > 0 {
			switch args[0] {
			case "append":
				return appendDailyNote(cmd.Context(), cfg, args[1:], opt)
			case "prepend":
				return prependDailyNote(cmd.Context(), cfg, args[1:], opt)
			case "read":
				return readDailyNote(cmd.Context(), cfg, opt)
			default:
				return fmt.Errorf("unknown daily action: %s (use append, prepend, or read)", args[0])
			}
		}

		notePath := notes.BuildDailyNotePath(cfg.DiaryPath, dateOption.Date)

		if outputOption.PathOnly {
			fmt.Println(notePath)
			return nil
		}

		notePath, created, err := notes.EnsureDailyNote(cmd.Context(), cfg, dateOption.Date)
		if err != nil {
			return fmt.Errorf("failed to create daily note: %w", err)
		}
		if created {
			fmt.Printf("✓ Created: %s\n", notePath)
		}

		return openInEditor(cmd.Context(), notePath)
	},
}

func openInEditor(ctx context.Context, path string) error {
	return notes.OpenInEditorWithContext(ctx, path)
}
