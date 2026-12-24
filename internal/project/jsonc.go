package project

func stripJSONC(src []byte) []byte {
	return stripTrailingCommas(stripComments(src))
}

func copyString(src, out []byte, i int) ([]byte, int) {
	for i < len(src) {
		b := src[i]
		out = append(out, b)
		if b == '\\' && i+1 < len(src) {
			out = append(out, src[i+1])
			i += 2
			continue
		}
		i++
		if b == '"' {
			break
		}
	}
	return out, i
}

func stripComments(src []byte) []byte {
	out := make([]byte, 0, len(src))
	for i := 0; i < len(src); {
		switch {
		case src[i] == '"':
			out = append(out, '"')
			out, i = copyString(src, out, i+1)
		case src[i] == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case src[i] == '/' && i+1 < len(src) && src[i+1] == '*':
			i += 2
			for i+1 < len(src) && (src[i] != '*' || src[i+1] != '/') {
				i++
			}
			i += 2
		default:
			out = append(out, src[i])
			i++
		}
	}
	return out
}

func isASCIISpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func stripTrailingCommas(src []byte) []byte {
	out := make([]byte, 0, len(src))
	for i := 0; i < len(src); {
		b := src[i]
		if b == '"' {
			out = append(out, '"')
			out, i = copyString(src, out, i+1)
			continue
		}
		if b == ',' {
			j := i + 1
			for j < len(src) && isASCIISpace(src[j]) {
				j++
			}
			if j < len(src) && (src[j] == '}' || src[j] == ']') {
				i++
				continue
			}
		}
		out = append(out, b)
		i++
	}
	return out
}
