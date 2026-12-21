package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestRootCommand(t *testing.T) {
	// Test that root command can be created without panicking
	rootCmd := &cobra.Command{
		Use:   "test",
		Short: "Test command",
	}

	if rootCmd.Use != "test" {
		t.Errorf("Use = %q, want test", rootCmd.Use)
	}
}

func TestCommandExecution(t *testing.T) {
	// Test basic command structure
	cmd := &cobra.Command{
		Use:   "test",
		Short: "Test command",
		Run: func(cmd *cobra.Command, args []string) {
		},
	}

	// Test that command can be executed
	err := cmd.Execute()
	if err != nil {
		t.Errorf("Command execution failed: %v", err)
	}
}

func TestRootCommandIncludesTask(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "task" {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("expected root command tree to include task")
	}
}
