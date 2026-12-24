package item

import (
	"slices"
	"testing"
)

func TestMergeFirstWins(t *testing.T) {
	got := Merge(
		[]Item{{Name: "run", Desc: "hardcoded"}},
		[]Item{{Name: "run", Desc: "scraped"}, {Name: "x", Desc: "new"}},
	)
	want := []Item{{Name: "run", Desc: "hardcoded"}, {Name: "x", Desc: "new"}}
	if !slices.Equal(got, want) {
		t.Fatalf("Merge = %v, want %v", got, want)
	}
}

func TestRender(t *testing.T) {
	cases := []struct {
		name  string
		items []Item
		want  string
		ok    bool
	}{
		{"empty offers nothing", nil, "", false},
		{"prompt then tab-separated lines", []Item{{Name: "dev", Desc: "vite"}, {Name: "x", Desc: ""}}, "npm run\ndev\tvite\nx\t\n", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, ok := Render("npm run", tc.items)
			if ok != tc.ok || string(out) != tc.want {
				t.Fatalf("Render = %q, %v; want %q, %v", out, ok, tc.want, tc.ok)
			}
		})
	}
}
