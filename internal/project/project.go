package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/item"
)

const (
	packageJSON = "package.json"
	denoJSON    = "deno.json"
	denoJSONC   = "deno.jsonc"
	nodeModules = "node_modules"

	fieldScripts = "scripts"
	fieldTasks   = "tasks"

	descBin        = "[bin]"
	descFile       = "[file]"
	labelWorkspace = "[workspace] "

	workspaceDepth   = 4
	workspaceScanCap = 400
	workspaceCap     = 200

	sourceDepth   = 2
	sourceScanCap = 200
	sourceCap     = 30
)

var sourceExts = []string{".ts", ".js", ".mts", ".mjs"}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func FindUp(start, file string) (string, bool) {
	for dir := start; ; {
		candidate := filepath.Join(dir, file)
		if isFile(candidate) {
			return candidate, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

func readEntries(path, field string) []item.Item {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	items, err := entries(raw, field)
	if err != nil {
		return nil
	}
	return items
}

func Scripts(dir string) []item.Item {
	path, ok := FindUp(dir, packageJSON)
	if !ok {
		return nil
	}
	return readEntries(path, fieldScripts)
}

func DenoTasks(dir string) []item.Item {
	path, ok := FindUp(dir, denoJSON)
	if !ok {
		path, ok = FindUp(dir, denoJSONC)
	}
	if !ok {
		return nil
	}
	return readEntries(path, fieldTasks)
}

func Bins(dir string) []item.Item {
	pkg, ok := FindUp(dir, packageJSON)
	if !ok {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(filepath.Dir(pkg), nodeModules, ".bin"))
	if err != nil {
		return nil
	}
	items := make([]item.Item, 0, len(entries))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		items = append(items, item.Item{Name: e.Name(), Desc: descBin})
	}
	return items
}

func skipped(name string) bool {
	return name == nodeModules || strings.HasPrefix(name, ".")
}

func isDir(dir string, e fs.DirEntry) bool {
	if e.Type()&fs.ModeSymlink == 0 {
		return e.IsDir()
	}
	info, err := os.Stat(filepath.Join(dir, e.Name()))
	return err == nil && info.IsDir()
}

func Workspaces(dir string) []item.Item {
	root := dir
	if pkg, ok := FindUp(dir, packageJSON); ok {
		root = filepath.Dir(pkg)
	}
	var found []item.Item
	collectPackages(root, root, 0, &found)
	slices.SortFunc(found, func(a, b item.Item) int {
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return strings.Compare(a.Desc, b.Desc)
	})
	found = slices.Compact(found)
	if len(found) > workspaceCap {
		found = found[:workspaceCap]
	}
	for i := range found {
		found[i].Desc = labelWorkspace + found[i].Desc
	}
	return found
}

func collectPackages(root, dir string, depth int, found *[]item.Item) {
	if depth > workspaceDepth || len(*found) >= workspaceScanCap {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if skipped(e.Name()) || !isDir(dir, e) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		pkg := filepath.Join(path, packageJSON)
		if isFile(pkg) {
			rel, _ := filepath.Rel(root, path)
			name := rel
			if raw, err := os.ReadFile(pkg); err == nil {
				if n, ok := packageName(raw); ok {
					name = n
				}
			}
			*found = append(*found, item.Item{Name: name, Desc: rel})
		}
		collectPackages(root, path, depth+1, found)
	}
}

func DenoFiles(dir string) []item.Item {
	var files []string
	collectSources(dir, "", 0, &files)
	slices.Sort(files)
	if len(files) > sourceCap {
		files = files[:sourceCap]
	}
	items := make([]item.Item, len(files))
	for i, f := range files {
		items[i] = item.Item{Name: f, Desc: descFile}
	}
	return items
}

func collectSources(dir, rel string, depth int, files *[]string) {
	if depth > sourceDepth || len(*files) >= sourceScanCap {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if skipped(name) {
			continue
		}
		path := filepath.Join(rel, name)
		if isDir(dir, e) {
			collectSources(filepath.Join(dir, name), path, depth+1, files)
			continue
		}
		if slices.Contains(sourceExts, filepath.Ext(name)) {
			*files = append(*files, path)
		}
	}
}
