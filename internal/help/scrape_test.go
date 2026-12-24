package help

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/item"
)

func TestSlot(t *testing.T) {
	cases := map[string]string{"": "top", "run": "run", "run-script": "run-script", "a/b é": "a-b--"}
	for in, want := range cases {
		if got := slot(in); got != want {
			t.Errorf("slot(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCachedSpawnsOncePerBinaryState(t *testing.T) {
	bin := t.TempDir()
	cache := filepath.Join(t.TempDir(), "cache")
	tool := filepath.Join(bin, "fake")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\necho \"  build   compile things\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := NewScraper(cache, bin, "1.2.3")
	want := []item.Item{{Name: "build", Desc: "compile things"}}

	if got := s.Commands("fake"); !slices.Equal(got, want) {
		t.Fatalf("cold Commands = %v, want %v", got, want)
	}
	if err := os.WriteFile(tool, []byte("#!/bin/sh\nexit 1\n#############################\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(tool, time0, time0); err != nil {
		t.Fatal(err)
	}
	if got := s.Commands("fake"); len(got) != 0 {
		t.Fatalf("a changed binary must rescrape, got %v", got)
	}
	entries, err := os.ReadDir(cache)
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, e := range entries {
		kept = append(kept, e.Name())
	}
	if len(kept) != 1 || !strings.HasPrefix(kept[0], "cmd_fake___") {
		t.Fatalf("cache dir = %v, want exactly the current entry", kept)
	}

	if err := os.Remove(tool); err != nil {
		t.Fatal(err)
	}
	if got := s.Commands("fake"); got != nil {
		t.Fatalf("a tool absent from PATH offers nothing, got %v", got)
	}
}

func TestCacheHitDoesNotRun(t *testing.T) {
	bin := t.TempDir()
	cache := t.TempDir()
	tool := filepath.Join(bin, "fake")
	marker := filepath.Join(t.TempDir(), "ran")
	script := "#!/bin/sh\necho x >> " + marker + "\necho \"  --flag   a flag\"\n"
	if err := os.WriteFile(tool, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	s := NewScraper(cache, bin, "1.2.3")
	for range 3 {
		if got := s.Flags("fake", ""); len(got) != 1 || got[0].Name != "--flag" {
			t.Fatalf("Flags = %v", got)
		}
	}
	ran, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(ran), "x"); n != 1 {
		t.Fatalf("tool ran %d times, want 1", n)
	}
}

var time0 = time.Unix(1_000_000, 0)
