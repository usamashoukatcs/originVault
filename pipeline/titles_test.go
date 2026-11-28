package pipeline

import (
	"strings"
	"testing"
)

func TestCleanTitleVariants(t *testing.T) {
	got := cleanTitleVariants([]TitleVariant{
		{Title: `  "The Scooter That Was Meant To Replace Cars"  `, Angle: " stakes "},
		{Title: "the scooter that was meant to replace cars", Angle: "dup"},
		{Title: "Segway: The Rise And Fall", Angle: "same as current"},
		{Title: "", Angle: "empty"},
		{Title: strings.Repeat("x", 101), Angle: "too long"},
		{Title: "Why Dean Kamen Holds 440 Patents", Angle: "person"},
	}, "Segway: The Rise and Fall")

	if len(got) != 2 {
		t.Fatalf("got %d variants, want 2: %+v", len(got), got)
	}
	if got[0].Title != "The Scooter That Was Meant To Replace Cars" || got[0].Angle != "stakes" {
		t.Errorf("first variant not cleaned: %+v", got[0])
	}
}
