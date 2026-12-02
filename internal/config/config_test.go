package config

import (
	"os"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if c, err := Load(); err != nil || c.ApifyToken != "" {
		t.Fatalf("Load() on missing file = %+v, %v; want empty, nil", c, err)
	}
	if err := Save(Config{ApifyToken: "apify_api_x", Keywords: []string{"a", "b"}}); err != nil {
		t.Fatal(err)
	}
	c, err := Load()
	if err != nil || c.ApifyToken != "apify_api_x" || len(c.Keywords) != 2 || c.Keywords[1] != "b" {
		t.Fatalf("Load() = %+v, %v", c, err)
	}
	p, _ := Path()
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %o, want 600", fi.Mode().Perm())
	}
}
