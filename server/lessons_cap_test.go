package server

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func lessonsFixture(n int, action string) []db.Lesson {
	out := make([]db.Lesson, 0, n)
	for i := range n {
		out = append(out, db.Lesson{ID: int64(i + 1), Kind: "positive", Cue: fmt.Sprintf("cue-%02d", i), Action: action, Support: 1})
	}
	return out
}

func TestLessonsBlockCapsAtTwelve(t *testing.T) {
	block, ids := renderLessonsBlock(lessonsFixture(13, "short action"))
	if len(ids) != 12 {
		t.Fatalf("rendered %d lessons, want 12", len(ids))
	}
	if !strings.Contains(block, "[+1 more]") {
		t.Fatalf("missing overflow marker:\n%s", block)
	}
}

func TestLessonsBlockTruncatesAt4KiB(t *testing.T) {
	block, _ := renderLessonsBlock(lessonsFixture(40, strings.Repeat("a", 400)))
	if !strings.Contains(block, "more]") {
		t.Fatalf("expected a truncation marker")
	}
	if len(block) > lessonsBlockMaxChars+24 {
		t.Fatalf("block %d bytes, want <= %d plus marker", len(block), lessonsBlockMaxChars)
	}
}

func TestLessonsBlockOrdersVerifiedFirst(t *testing.T) {
	lessons := []db.Lesson{
		{ID: 1, Kind: "positive", Cue: "unverified-high", Action: "a", Support: 50},
		{ID: 2, Kind: "positive", Cue: "verified-low", Action: "b", Support: 1, SourceVerified: true},
	}
	block, _ := renderLessonsBlock(lessons)
	vi := strings.Index(block, "verified-low")
	ui := strings.Index(block, "unverified-high")
	if vi < 0 || ui < 0 || vi > ui {
		t.Fatalf("verified lesson not first (vi=%d ui=%d):\n%s", vi, ui, block)
	}
}
