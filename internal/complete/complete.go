package complete

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/item"
	"github.com/stubbedev/zsh-fzf-npm-run/internal/project"
	"github.com/stubbedev/zsh-fzf-npm-run/internal/wellknown"
)

type Help interface {
	Commands(tool string) []item.Item
	Flags(tool, sub string) []item.Item
}

type mode int

const (
	modeNone mode = iota
	modeScripts
	modeDenoTasks
	modeDenoRun
	modeBins
)

const (
	toolDeno = "deno"
	subRun   = "run"
	subTask  = "task"

	promptWorkspace = "workspace"
	labelScript     = "script"
	labelTask       = "task"
)

var (
	dirFlags       = []string{"--cwd", "--prefix", "-C", "--dir", "--chdir"}
	workspaceFlags = []string{"--filter", "-F", "--workspace", "-w"}
	executors      = []string{"npx", "bunx", "pnpx"}
	scriptRunners  = []string{"yarn", "bun", "pnpm"}
)

func takesValue(flag string) bool {
	return slices.Contains(dirFlags, flag) || slices.Contains(workspaceFlags, flag)
}

func toolName(word string) string {
	trimmed := strings.TrimRight(word, "/")
	if trimmed == "" {
		return word
	}
	base := filepath.Base(trimmed)
	if base == ".." || base == "." {
		return word
	}
	return base
}

func Complete(h Help, cwd string, current int, words []string) ([]byte, bool) {
	if len(words) == 0 {
		return nil, false
	}
	tool := toolName(words[0])

	curIdx := max(current-1, 0)
	cur := ""
	if curIdx < len(words) {
		cur = words[curIdx]
	}
	curIsFlag := strings.HasPrefix(cur, "-")

	var typed []string
	if end := min(curIdx, len(words)); end >= 1 {
		typed = words[1:end]
	}
	positionals, baseDir := parseTyped(typed, cwd)
	sub := ""
	if len(positionals) > 0 {
		sub = positionals[0]
	}

	if curIdx >= 1 && curIdx-1 < len(words) {
		prev := words[curIdx-1]
		if slices.Contains(workspaceFlags, prev) {
			return item.Render(promptWorkspace, project.Workspaces(baseDir))
		}
		if slices.Contains(dirFlags, prev) {
			return nil, false
		}
	}

	if slices.Contains(executors, tool) {
		if !curIsFlag {
			return item.Render(tool, project.Bins(baseDir))
		}
		if sub != "" {
			return nil, false
		}
		return item.Render(tool, h.Flags(tool, ""))
	}

	if curIsFlag {
		prompt := tool
		if sub != "" {
			prompt = tool + " " + sub
		}
		return item.Render(prompt, h.Flags(tool, sub))
	}

	for _, p := range slices.Backward(positionals) {
		m := subcommandMode(tool, p)
		if m == modeNone {
			continue
		}
		if positionals[len(positionals)-1] != p {
			return nil, false
		}
		return completeArgument(m, tool+" "+p, baseDir)
	}

	if len(positionals) > 0 {
		return nil, false
	}

	items := item.Merge(wellknown.Commands(tool), h.Commands(tool))
	switch {
	case slices.Contains(scriptRunners, tool):
		items = item.Merge(items, item.Labeled(project.Scripts(baseDir), labelScript))
	case tool == toolDeno:
		items = item.Merge(items, item.Labeled(project.DenoTasks(baseDir), labelTask))
	}
	return item.Render(tool, items)
}

func completeArgument(m mode, prompt, baseDir string) ([]byte, bool) {
	switch m {
	case modeScripts:
		return item.Render(prompt, project.Scripts(baseDir))
	case modeDenoTasks:
		return item.Render(prompt, project.DenoTasks(baseDir))
	case modeDenoRun:
		return item.Render(prompt, item.Merge(project.DenoTasks(baseDir), project.DenoFiles(baseDir)))
	case modeBins:
		return item.Render(prompt, project.Bins(baseDir))
	}
	return nil, false
}

func subcommandMode(tool, sub string) mode {
	if tool == toolDeno {
		switch sub {
		case subRun:
			return modeDenoRun
		case subTask:
			return modeDenoTasks
		}
		return modeNone
	}
	if wellknown.IsRunSubcommand(tool, sub) {
		return modeScripts
	}
	if wellknown.IsExecSubcommand(tool, sub) {
		return modeBins
	}
	return modeNone
}

func parseTyped(typed []string, cwd string) ([]string, string) {
	var positionals []string
	base := cwd
	for i := 0; i < len(typed); {
		tok := typed[i]
		if flag, val, ok := strings.Cut(tok, "="); ok {
			if slices.Contains(dirFlags, flag) {
				base = resolveDir(cwd, val)
			}
			i++
			continue
		}
		if takesValue(tok) {
			if slices.Contains(dirFlags, tok) && i+1 < len(typed) {
				base = resolveDir(cwd, typed[i+1])
			}
			i += 2
			continue
		}
		if !strings.HasPrefix(tok, "-") {
			positionals = append(positionals, tok)
		}
		i++
	}
	return positionals, base
}

func resolveDir(cwd, val string) string {
	if filepath.IsAbs(val) {
		return val
	}
	return filepath.Join(cwd, val)
}
