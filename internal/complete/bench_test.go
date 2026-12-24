package complete

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/help"
)

func BenchmarkCompleteWarm(b *testing.B) {
	root := b.TempDir()
	bin := filepath.Join(root, "bin")
	project := filepath.Join(root, "project")
	files := map[string]string{
		filepath.Join(bin, "npm"):              "#!/bin/sh\nif [ \"$1\" = help ]; then printf 'All commands:\\n    access, run-script, install\\n\\nend\\n'; else printf 'Options:\\n[-S|--save] [-g|--global]\\n'; fi\n",
		filepath.Join(project, "package.json"): `{"name":"p","scripts":{"dev":"vite","build":"tsc && vite build","test":"vitest"},"dependencies":{"vite":"^7"}}`,
	}
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			b.Fatal(err)
		}
	}
	scraper := help.NewScraper(filepath.Join(root, "cache"), bin, "0.0.0")
	cases := []struct {
		name  string
		words []string
	}{
		{"scripts", []string{"npm", "run", ""}},
		{"top-level", []string{"npm", ""}},
		{"flags", []string{"npm", "install", "-"}},
	}
	for _, tc := range cases {
		if _, ok := Complete(scraper, project, len(tc.words), tc.words); !ok {
			b.Fatalf("%s: no output", tc.name)
		}
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Complete(scraper, project, len(tc.words), tc.words)
			}
		})
	}
}
