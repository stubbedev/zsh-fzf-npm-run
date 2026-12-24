package item

type Item struct {
	Name string
	Desc string
}

func Merge(into, extra []Item) []Item {
	if len(extra) == 0 {
		return into
	}
	seen := make(map[string]struct{}, len(into)+len(extra))
	for _, it := range into {
		seen[it.Name] = struct{}{}
	}
	for _, it := range extra {
		if _, ok := seen[it.Name]; ok {
			continue
		}
		seen[it.Name] = struct{}{}
		into = append(into, it)
	}
	return into
}

func Labeled(items []Item, label string) []Item {
	prefix := "[" + label + "] "
	for i := range items {
		items[i].Desc = prefix + items[i].Desc
	}
	return items
}

func Render(prompt string, items []Item) ([]byte, bool) {
	if len(items) == 0 {
		return nil, false
	}
	size := len(prompt) + 1
	for _, it := range items {
		size += len(it.Name) + len(it.Desc) + 2
	}
	out := make([]byte, 0, size)
	out = append(out, prompt...)
	out = append(out, '\n')
	for _, it := range items {
		out = append(out, it.Name...)
		out = append(out, '\t')
		out = append(out, it.Desc...)
		out = append(out, '\n')
	}
	return out, true
}
