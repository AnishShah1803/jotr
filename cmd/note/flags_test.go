package cmd

import "testing"

func TestCaptureTaskFlagRegistered(t *testing.T) {
	if CaptureCmd.Flags().Lookup("task") == nil {
		t.Fatal("capture must register a --task flag")
	}
}
