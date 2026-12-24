package help

import (
	"slices"
	"testing"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/item"
)

func names(items []item.Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Name
	}
	return out
}

func desc(t *testing.T, items []item.Item, name string) string {
	t.Helper()
	for _, it := range items {
		if it.Name == name {
			return it.Desc
		}
	}
	t.Fatalf("%s missing from %v", name, names(items))
	return ""
}

func TestParseNPMHelp(t *testing.T) {
	help := "npm <command>\n\nAll commands:\n\n    access, run-script, install,\n    test, view\n\nSpecify configs\n"
	got := names(parseNPMHelp(help))
	want := []string{"access", "run-script", "install", "test", "view"}
	if !slices.Equal(got, want) {
		t.Fatalf("parseNPMHelp = %v, want %v", got, want)
	}
}

func TestParseIndentedHelp(t *testing.T) {
	help := "Usage: pnpm\n\n  i, install    Install all dependencies\n  add\n        deep    too deep\n Notes\n"
	got := parseIndentedHelp("pnpm", help)
	want := []item.Item{
		{Name: "install", Desc: "Install all dependencies"},
		{Name: "add", Desc: "pnpm command"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("parseIndentedHelp = %v, want %v", got, want)
	}
}

func TestFlagsFromHelp(t *testing.T) {
	cases := []struct {
		name  string
		tool  string
		help  string
		want  []string
		descs map[string]string
	}{
		{
			name:  "generic layout",
			tool:  "pnpm",
			help:  "\nOptions:\n  -c, --config <FILE>   path to config\n      --[no-]color      toggle color\n      --dry-run         no changes\n",
			want:  []string{"--config", "-c", "--color", "--dry-run"},
			descs: map[string]string{"--config": "path to config"},
		},
		{
			name: "short and long",
			tool: "pnpm",
			help: "\nOptions:\n  -g, --global      install globally\n",
			want: []string{"--global", "-g"},
		},
		{
			name: "synopsis fallback",
			tool: "pnpm",
			help: "Usage:\nnpm install\n\nOptions:\n[-S|--save|--no-save|--save-dev] [-g|--global]\n[--install-strategy <hoisted|nested>]\n\naliases: add\n",
			want: []string{"-S", "--save", "--no-save", "--save-dev", "-g", "--global", "--install-strategy"},
		},
		{
			name: "npm 11 keeps synopsis-only flags and detail descriptions",
			tool: "npm",
			help: "Install a package\n\nUsage:\nnpm install [<package-spec> ...]\n\nOptions:\n[-S|--save|--no-save|--save-prod|--save-dev] [-g|--global]\n[--install-strategy <hoisted|nested|shallow|linked>]\n\n  -S|--save\n    Save installed packages to a package.json file as dependencies.\n\n  -g|--global\n    Operates in \"global\" mode.\n\n  --install-strategy\n    Sets the strategy for installing packages in node_modules.\n\naliases: add, i\n",
			want: []string{"--save", "-S", "--global", "-g", "--install-strategy", "--no-save", "--save-prod", "--save-dev"},
			descs: map[string]string{
				"--save":             "Save installed packages to a package.json file as dependencies.",
				"-g":                 "Operates in \"global\" mode.",
				"--install-strategy": "Sets the strategy for installing packages in node_modules.",
				"--save-dev":         "npm option",
			},
		},
		{
			name:  "next-line description needs a deeper indent",
			tool:  "pnpm",
			help:  "  --alpha\n  --beta   inline\nnot a description\n",
			want:  []string{"--alpha", "--beta"},
			descs: map[string]string{"--alpha": "", "--beta": "inline"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			flags := flagsFromHelp(tc.tool, tc.help)
			if got := names(flags); !slices.Equal(got, tc.want) {
				t.Fatalf("names = %v, want %v", got, tc.want)
			}
			for name, want := range tc.descs {
				if got := desc(t, flags, name); got != want {
					t.Errorf("desc(%s) = %q, want %q", name, got, want)
				}
			}
		})
	}
}

func TestLines(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"\n", []string{""}},
		{"a\r\nb\n", []string{"a", "b"}},
		{"a\nb\r", []string{"a", "b\r"}},
	}
	for _, tc := range cases {
		if got := lines(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("lines(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
