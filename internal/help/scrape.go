package help

import (
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/item"
)

const (
	namespaceCommands = "cmd"
	namespaceFlags    = "flags"
	slotCommands      = "_"
	slotTop           = "top"
	cacheSuffix       = ".cache"
	argHelp           = "--help"
	subHelp           = "help"

	cacheDirMode   = 0o750
	executableBits = 0o111
)

type Scraper struct {
	cacheDir string
	path     string
	version  string
}

func NewScraper(cacheDir, path, version string) Scraper {
	return Scraper{cacheDir: cacheDir, path: path, version: version}
}

func (s Scraper) Commands(tool string) []item.Item {
	return s.cached(namespaceCommands, tool, slotCommands, func(bin string) []item.Item {
		if tool == npmTool {
			return parseNPMHelp(run(bin, tool, subHelp))
		}
		return parseIndentedHelp(tool, run(bin, tool, argHelp))
	})
}

func (s Scraper) Flags(tool, sub string) []item.Item {
	return s.cached(namespaceFlags, tool, slot(sub), func(bin string) []item.Item {
		if sub == "" {
			return flagsFromHelp(tool, run(bin, tool, argHelp))
		}
		return flagsFromHelp(tool, run(bin, tool, sub, argHelp))
	})
}

func slot(sub string) string {
	if sub == "" {
		return slotTop
	}
	var b strings.Builder
	b.Grow(len(sub))
	for i, r := range sub {
		if r < utf8.RuneSelf && isAlnum(sub[i]) {
			b.WriteByte(sub[i])
			continue
		}
		b.WriteByte('-')
	}
	return b.String()
}

func run(bin, tool string, args ...string) string {
	cmd := &exec.Cmd{Path: bin, Args: append([]string{tool}, args...)}
	out, err := cmd.Output()
	var exited *exec.ExitError
	if err != nil && !errors.As(err, &exited) {
		return ""
	}
	return strings.ToValidUTF8(string(out), "\uFFFD")
}

func (s Scraper) which(tool string) (string, os.FileInfo, bool) {
	for _, dir := range filepath.SplitList(s.path) {
		candidate := filepath.Join(dir, tool)
		info, err := os.Stat(candidate)
		if err == nil && info.Mode().IsRegular() && info.Mode().Perm()&executableBits != 0 {
			return candidate, info, true
		}
	}
	return "", nil, false
}

func (s Scraper) key(bin string, info os.FileInfo) uint64 {
	mtime := max(info.ModTime().Unix(), 0)
	h := fnv.New64a()
	fmt.Fprintf(h, "%s:%d:%d:%s", bin, mtime, info.Size(), s.version)
	return h.Sum64()
}

func (s Scraper) cached(namespace, tool, slot string, generate func(bin string) []item.Item) []item.Item {
	bin, info, ok := s.which(tool)
	if !ok {
		return nil
	}
	prefix := namespace + "_" + tool + "_" + slot + "_"
	name := fmt.Sprintf("%s%016x%s", prefix, s.key(bin, info), cacheSuffix)
	path := filepath.Join(s.cacheDir, name)
	if text, err := os.ReadFile(path); err == nil && utf8.Valid(text) {
		return parseCache(string(text))
	}
	if os.MkdirAll(s.cacheDir, cacheDirMode) == nil {
		s.prune(prefix)
	}
	items := generate(bin)
	s.store(name, items)
	return items
}

func parseCache(text string) []item.Item {
	ls := lines(text)
	items := make([]item.Item, 0, len(ls))
	for _, l := range ls {
		if name, desc, ok := strings.Cut(l, "\t"); ok {
			items = append(items, item.Item{Name: name, Desc: desc})
		}
	}
	return items
}

func (s Scraper) prune(prefix string) {
	entries, err := os.ReadDir(s.cacheDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), prefix) {
			_ = os.Remove(filepath.Join(s.cacheDir, e.Name()))
		}
	}
}

func (s Scraper) store(name string, items []item.Item) {
	tmp, err := os.CreateTemp(s.cacheDir, "."+name+".*")
	if err != nil {
		return
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	var buf strings.Builder
	for _, it := range items {
		buf.WriteString(it.Name)
		buf.WriteByte('\t')
		buf.WriteString(it.Desc)
		buf.WriteByte('\n')
	}
	_, werr := tmp.WriteString(buf.String())
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		return
	}
	_ = os.Rename(tmp.Name(), filepath.Join(s.cacheDir, name))
}
