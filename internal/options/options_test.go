package options

import (
	"testing"
	"time"
)

func TestSetTargetDate_ExplicitDate(t *testing.T) {
	opt := NewDateOption()
	opt.dateValue = "2024-03-05"

	if err := opt.SetTargetDate(); err != nil {
		t.Fatalf("SetTargetDate() error = %v", err)
	}
	if got := opt.Date.Format("2006-01-02"); got != "2024-03-05" {
		t.Errorf("Date = %s, want 2024-03-05", got)
	}
}

func TestSetTargetDate_InvalidDate(t *testing.T) {
	opt := NewDateOption()
	opt.dateValue = "05/03/2024"

	if err := opt.SetTargetDate(); err == nil {
		t.Fatal("SetTargetDate() with invalid format should error")
	}
}

func TestSetTargetDate_DateConflictsWithYesterday(t *testing.T) {
	opt := NewDateOption()
	opt.dateValue = "2024-03-05"
	opt.Yesterday = true

	if err := opt.SetTargetDate(); err == nil {
		t.Fatal("SetTargetDate() with --date and --yesterday should error")
	}
}

func TestSetTargetDate_DefaultsToToday(t *testing.T) {
	opt := NewDateOption()

	if err := opt.SetTargetDate(); err != nil {
		t.Fatalf("SetTargetDate() error = %v", err)
	}
	if got, want := opt.Date.Format("2006-01-02"), time.Now().Format("2006-01-02"); got != want {
		t.Errorf("Date = %s, want %s", got, want)
	}
}
