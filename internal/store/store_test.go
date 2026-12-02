package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/m3chang/chihiro/internal/apify"
)

func TestSaveRecent(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "sub", "posts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	a := apify.Post{Code: "A", Username: "u", Text: "old", CreatedAt: t0, LikeCount: 1, URL: "ua", Keyword: "k"}
	b := apify.Post{Code: "B", Username: "v", Text: "new", CreatedAt: t0.Add(time.Hour), URL: "ub", Keyword: "k"}

	if n, err := s.Save([]apify.Post{a, b, {}}, t0); err != nil || n != 2 {
		t.Fatalf("first Save = %d, %v; want 2", n, err)
	}
	a.LikeCount = 9
	if n, err := s.Save([]apify.Post{a}, t0.Add(time.Minute)); err != nil || n != 0 {
		t.Fatalf("second Save = %d, %v; want 0", n, err)
	}

	got, err := s.Recent(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Code != "B" || got[1].Code != "A" || got[1].LikeCount != 9 || !got[1].CreatedAt.Equal(t0) {
		t.Fatalf("Recent = %+v", got)
	}
}
