package complete

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/item"
)

type noHelp struct{}

func (noHelp) Commands(string) []item.Item      { return nil }
func (noHelp) Flags(string, string) []item.Item { return nil }

type fixedHelp struct{}

func (fixedHelp) Commands(string) []item.Item {
	return []item.Item{{Name: "run", Desc: "scraped"}, {Name: "plugin-cmd", Desc: "p"}}
}

func (fixedHelp) Flags(tool, sub string) []item.Item {
	return []item.Item{{Name: "--" + tool + "-" + sub, Desc: "flag"}}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "package.json"), `{"workspaces":["packages/*"],"scripts":{"dev":"vite","build":"tsc"}}`)
	write(t, filepath.Join(root, "deno.json"), `{"tasks":{"ci":"deno check"}}`)
	write(t, filepath.Join(root, "node_modules/.bin/vite"), "")
	write(t, filepath.Join(root, "packages/api/package.json"), `{"name":"@acme/api","scripts":{"serve":"node ."}}`)
	write(t, filepath.Join(root, "packages/web/package.json"), `{"name":"@acme/web"}`)
	write(t, filepath.Join(root, "main.ts"), "")
	return root
}

func TestComplete(t *testing.T) {
	root := fixture(t)
	cases := []struct {
		name  string
		help  Help
		cwd   string
		words []string
		want  string
		none  bool
	}{
		{
			name: "npm base offers the run alias, built-in first", help: fixedHelp{}, words: []string{"npm", ""},
			want: "npm\nrun\trun a script defined in package.json\n",
		},
		{name: "scraped commands merge after the table", help: fixedHelp{}, words: []string{"npm", ""}, want: "plugin-cmd\tp\n"},
		{name: "npm install defers", words: []string{"npm", "install", ""}, none: true},
		{name: "npm run lists scripts in order", words: []string{"npm", "run", ""}, want: "npm run\ndev\tvite\nbuild\ttsc\n"},
		{name: "scripts survive a flag after run", words: []string{"npm", "run", "--silent", ""}, want: "dev\tvite\n"},
		{name: "a value flag consumes its value", words: []string{"npm", "--workspace", "pkg-a", "run", ""}, want: "dev\tvite\n"},
		{name: "pnpm filter value before run", words: []string{"pnpm", "--filter", "web", "run", ""}, want: "dev\tvite\n"},
		{name: "past the script slot defers", words: []string{"npm", "run", "dev", ""}, none: true},
		{name: "--prefix points at a nested package", words: []string{"npm", "--prefix", "packages/api", "run", ""}, want: "serve\tnode .\n"},
		{name: "--prefix= form", words: []string{"npm", "--prefix=packages/api", "run", ""}, want: "serve\tnode .\n"},
		{name: "-C form", words: []string{"npm", "-C", "packages/api", "run", ""}, want: "serve\tnode .\n"},
		{
			name: "workspace flag value lists packages", words: []string{"pnpm", "--filter", ""},
			want: "workspace\n@acme/api\t[workspace] packages/api\n@acme/web\t[workspace] packages/web\n",
		},
		{name: "directory flag value defers", words: []string{"npm", "--prefix", ""}, none: true},
		{name: "executor lists bins", words: []string{"npx", ""}, want: "npx\nvite\t[bin]\n"},
		{name: "executor flag before a package asks its own help", help: fixedHelp{}, words: []string{"npx", "--"}, want: "npx\n--npx-\tflag\n"},
		{name: "executor flag after a package defers", words: []string{"npx", "eslint", "--"}, none: true},
		{name: "flag on a subcommand", help: fixedHelp{}, words: []string{"npm", "install", "-"}, want: "npm install\n--npm-install\tflag\n"},
		{name: "exec subcommand lists bins", words: []string{"pnpm", "dlx", ""}, want: "pnpm dlx\nvite\t[bin]\n"},
		{name: "yarn top level labels scripts", words: []string{"yarn", ""}, want: "dev\t[script] vite\n"},
		{name: "deno top level labels tasks", words: []string{"deno", ""}, want: "ci\t[task] deno check\n"},
		{name: "deno run merges tasks and files", words: []string{"deno", "run", ""}, want: "deno run\nci\tdeno check\nmain.ts\t[file]\n"},
		{name: "tool given by path", words: []string{"/usr/bin/npm", "run", ""}, want: "npm run\n"},
		{name: "no words", words: nil, none: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := tc.help
			if h == nil {
				h = noHelp{}
			}
			cwd := tc.cwd
			if cwd == "" {
				cwd = root
			}
			out, ok := Complete(h, cwd, len(tc.words), tc.words)
			if tc.none {
				if ok {
					t.Fatalf("want nothing, got %q", out)
				}
				return
			}
			if !ok || !strings.Contains(string(out), tc.want) {
				t.Fatalf("output %q (ok=%v) lacks %q", out, ok, tc.want)
			}
		})
	}
}
