package help

import (
	"strings"
	"unicode"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/item"
)

const (
	npmTool          = "npm"
	npmCommandsTitle = "All commands:"
	npmOptionsTitle  = "Options:"
	descNPMCommand   = "npm command"
	descNPMOption    = "npm option"
	commandSuffix    = " command"
	negationMarker   = "[no-]"
	columnGap        = "  "

	minIndent = 2
	maxIndent = 6
)

func lines(text string) []string {
	if text == "" {
		return nil
	}
	terminated := strings.HasSuffix(text, "\n")
	out := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	last := len(out) - 1
	for i, l := range out {
		if i < last || terminated {
			out[i] = strings.TrimSuffix(l, "\r")
		}
	}
	return out
}

func indentOf(line string) (int, string) {
	rest := strings.TrimLeftFunc(line, unicode.IsSpace)
	return len(line) - len(rest), rest
}

func splitColumns(s string) (string, string) {
	if pos := strings.Index(s, columnGap); pos >= 0 {
		return s[:pos], strings.TrimSpace(s[pos:])
	}
	return s, ""
}

func isCommandName(s string) bool {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}

func isAlnum(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func parseNPMHelp(text string) []item.Item {
	var out []item.Item
	inSection := false
	for _, line := range lines(text) {
		if strings.HasPrefix(line, npmCommandsTitle) {
			inSection = true
			continue
		}
		if !inSection {
			continue
		}
		if line != "" && !startsWithSpace(line) {
			break
		}
		for tok := range strings.SplitSeq(line, ",") {
			if name := strings.TrimSpace(tok); isCommandName(name) {
				out = append(out, item.Item{Name: name, Desc: descNPMCommand})
			}
		}
	}
	return out
}

func startsWithSpace(s string) bool {
	for _, r := range s {
		return unicode.IsSpace(r)
	}
	return false
}

func parseIndentedHelp(tool, text string) []item.Item {
	var out []item.Item
	for _, line := range lines(text) {
		indent, rest := indentOf(line)
		if indent < minIndent || indent > maxIndent {
			continue
		}
		name, desc := splitColumns(rest)
		name = strings.TrimSpace(name)
		if i := strings.LastIndexByte(name, ','); i >= 0 {
			name = name[i+1:]
		}
		name = strings.TrimSpace(name)
		if !isCommandName(name) {
			continue
		}
		if desc == "" {
			desc = tool + commandSuffix
		}
		out = append(out, item.Item{Name: name, Desc: desc})
	}
	return out
}

func flagsFromHelp(tool, text string) []item.Item {
	flags := parseFlags(text)
	if tool == npmTool || len(flags) == 0 {
		flags = item.Merge(flags, parseNPMFlags(text))
	}
	return flags
}

func isFlagSeparator(r rune) bool {
	return r == ',' || r == '|' || unicode.IsSpace(r)
}

func parseFlags(text string) []item.Item {
	var out []item.Item
	seen := map[string]struct{}{}
	awaiting := false
	awaitIndent, awaitFrom := 0, 0
	for _, line := range lines(text) {
		indent, t := indentOf(line)
		if !strings.HasPrefix(t, "-") {
			if awaiting {
				awaiting = false
				if t != "" && indent > awaitIndent {
					desc := strings.TrimRightFunc(t, unicode.IsSpace)
					for i := awaitFrom; i < len(out); i++ {
						out[i].Desc = desc
					}
				}
			}
			continue
		}
		flagPart, desc := splitColumns(t)
		flagPart = strings.ReplaceAll(flagPart, negationMarker, "")
		var long, short string
		for _, piece := range strings.FieldsFunc(flagPart, isFlagSeparator) {
			cleaned := cleanFlag(piece)
			switch {
			case strings.HasPrefix(cleaned, "--") && long == "":
				long = cleaned
			case len(cleaned) == 2 && cleaned[0] == '-' && short == "":
				short = cleaned
			}
		}
		first := len(out)
		for _, flag := range [...]string{long, short} {
			if flag == "" {
				continue
			}
			if _, ok := seen[flag]; ok {
				continue
			}
			seen[flag] = struct{}{}
			out = append(out, item.Item{Name: flag, Desc: desc})
		}
		awaiting = desc == "" && len(out) > first
		awaitIndent, awaitFrom = indent, first
	}
	return out
}

func cleanFlag(piece string) string {
	p := strings.TrimSpace(piece)
	if !strings.HasPrefix(p, "-") {
		return ""
	}
	flag := p
	if end := strings.IndexAny(p, "=["); end >= 0 {
		flag = p[:end]
	}
	body := strings.TrimLeft(flag, "-")
	if body == "" {
		return ""
	}
	for i := range len(body) {
		if !isAlnum(body[i]) && body[i] != '-' {
			return ""
		}
	}
	return flag
}

func parseNPMFlags(text string) []item.Item {
	var out []item.Item
	seen := map[string]struct{}{}
	inOpts := false
	for _, line := range lines(text) {
		trimmed := strings.TrimSpace(line)
		if trimmed == npmOptionsTitle {
			inOpts = true
			continue
		}
		if !inOpts {
			continue
		}
		if trimmed == "" {
			break
		}
		for i := 0; i < len(line); {
			if line[i] != '-' {
				i++
				continue
			}
			start := i
			long := i+1 < len(line) && line[i+1] == '-'
			if long {
				i += 2
			} else {
				i++
			}
			bodyStart := i
			for i < len(line) && (isAlnum(line[i]) || line[i] == '-') {
				i++
			}
			bodyLen := i - bodyStart
			ok := bodyLen >= 2
			if !long {
				ok = bodyLen == 1 && isAlnum(line[bodyStart])
			}
			if !ok {
				continue
			}
			flag := line[start:i]
			if _, dup := seen[flag]; dup {
				continue
			}
			seen[flag] = struct{}{}
			out = append(out, item.Item{Name: flag, Desc: descNPMOption})
		}
	}
	return out
}
