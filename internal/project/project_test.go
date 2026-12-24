package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/item"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestEntries(t *testing.T) {
	cases := []struct {
		name  string
		src   string
		field string
		want  []item.Item
	}{
		{
			name:  "scripts keep file order",
			src:   `{"scripts":{"dev":"vite","build":"tsc && vite build","a":"x"}}`,
			field: "scripts",
			want:  []item.Item{{Name: "dev", Desc: "vite"}, {Name: "build", Desc: "tsc && vite build"}, {Name: "a", Desc: "x"}},
		},
		{
			name:  "duplicate key keeps its first position and last value",
			src:   `{"scripts":{"b":"1","a":"2","b":"3"}}`,
			field: "scripts",
			want:  []item.Item{{Name: "b", Desc: "3"}, {Name: "a", Desc: "2"}},
		},
		{
			name: "JSONC comments and trailing commas",
			src: `{
				// leading comment
				"tasks": {
					"dev": "deno run main.ts", // trailing line comment
					"build": "deno task check", /* block */
				},
			}`,
			field: "tasks",
			want:  []item.Item{{Name: "dev", Desc: "deno run main.ts"}, {Name: "build", Desc: "deno task check"}},
		},
		{
			name:  "slashes and multibyte inside strings survive",
			src:   `{ "scripts": { "greet": "echo café — https://x/y" }, /* c */ }`,
			field: "scripts",
			want:  []item.Item{{Name: "greet", Desc: "echo café — https://x/y"}},
		},
		{
			name:  "task objects surface command, then description, then compact JSON",
			src:   `{"tasks":{"a":{"description":"d","command":"c"},"b":{"description":"only"},"c":{"command":1,"description":"skipped"},"d":{"x":[1,2.5,true,null,"q\"\u00e9\n"],"x":{"y":1e3}},"e":10,"f":-0,"g":1e-7,"h":1.5e16,"i":1e22}}`,
			field: "tasks",
			want: []item.Item{
				{Name: "a", Desc: "c"},
				{Name: "b", Desc: "only"},
				{Name: "c", Desc: `{"command":1,"description":"skipped"}`},
				{Name: "d", Desc: `{"x":{"y":1000.0}}`},
				{Name: "e", Desc: "10"},
				{Name: "f", Desc: "-0.0"},
				{Name: "g", Desc: "1e-7"},
				{Name: "h", Desc: "1.5e+16"},
				{Name: "i", Desc: "1e+22"},
			},
		},
		{
			name:  "compact JSON escapes like serde",
			src:   `{"tasks":{"a":["q\"\u00e9\n\u0001<>"]}}`,
			field: "tasks",
			want:  []item.Item{{Name: "a", Desc: "[\"q\\\"é\\n\\u0001<>\"]"}},
		},
		{name: "field that is not an object", src: `{"scripts":["a"]}`, field: "scripts"},
		{name: "missing field", src: `{"name":"x"}`, field: "scripts"},
		{name: "top level that is not an object", src: `["scripts"]`, field: "scripts"},
		{name: "broken JSON", src: `{"scripts":{"a":}`, field: "scripts"},
		{name: "not UTF-8", src: "{\"scripts\":{\"a\":\"\xff\"}}", field: "scripts"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := entries([]byte(tc.src), tc.field)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("entries = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStripJSONC(t *testing.T) {
	cases := []struct{ in, want string }{
		{`{"a":"//x",/*c*/"b":1,}`, `{"a":"//x","b":1}`},
		{"{\"a\":\"\\\"//\" // c\n}", "{\"a\":\"\\\"//\" \n}"},
		{`[1,2 , ]`, `[1,2  ]`},
		{`{"a":"x,}"}`, `{"a":"x,}"}`},
		{`/* unterminated`, ``},
	}
	for _, tc := range cases {
		if got := string(stripJSONC([]byte(tc.in))); got != tc.want {
			t.Errorf("stripJSONC(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestReaders(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "package.json"), `{"scripts":{"dev":"vite"}}`)
	write(t, filepath.Join(root, "deno.jsonc"), `{"tasks":{"t":"deno test"}}`)
	write(t, filepath.Join(root, "node_modules/.bin/vite"), "")
	write(t, filepath.Join(root, "node_modules/.bin/eslint"), "")
	write(t, filepath.Join(root, "node_modules/.bin/.hidden"), "")
	write(t, filepath.Join(root, "packages/api/package.json"), `{"name":"@acme/api"}`)
	write(t, filepath.Join(root, "packages/web/package.json"), `{}`)
	write(t, filepath.Join(root, "packages/web/node_modules/x/package.json"), `{"name":"x"}`)
	write(t, filepath.Join(root, "src/main.ts"), "")
	write(t, filepath.Join(root, "src/a/b/deep.ts"), "")
	write(t, filepath.Join(root, "src/a/b/c/too-deep.ts"), "")
	write(t, filepath.Join(root, "src/notes.md"), "")
	nested := filepath.Join(root, "src", "a")

	cases := []struct {
		name string
		got  []item.Item
		want []item.Item
	}{
		{"scripts found walking up", Scripts(nested), []item.Item{{Name: "dev", Desc: "vite"}}},
		{"deno.jsonc when deno.json is absent", DenoTasks(nested), []item.Item{{Name: "t", Desc: "deno test"}}},
		{"bins sorted without dotfiles", Bins(nested), []item.Item{{Name: "eslint", Desc: "[bin]"}, {Name: "vite", Desc: "[bin]"}}},
		{"workspaces by name, falling back to path", Workspaces(nested), []item.Item{
			{Name: "@acme/api", Desc: "[workspace] packages/api"},
			{Name: "packages/web", Desc: "[workspace] packages/web"},
		}},
		{"deno files three levels deep", DenoFiles(filepath.Join(root, "src")), []item.Item{
			{Name: "a/b/deep.ts", Desc: "[file]"},
			{Name: "main.ts", Desc: "[file]"},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !slices.Equal(tc.got, tc.want) {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}
