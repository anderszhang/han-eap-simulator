package smlutil

import "strings"

// NormalizeCompat rewrites common SML aliases into names accepted by go-secs.
func NormalizeCompat(content string) string {
	var sb strings.Builder
	sb.Grow(len(content))

	inSingleQuote := false
	inDoubleQuote := false
	for i := 0; i < len(content); {
		ch := content[i]
		if ch == '\'' && !inDoubleQuote {
			inSingleQuote = !inSingleQuote
			sb.WriteByte(ch)
			i++
			continue
		}
		if ch == '"' && !inSingleQuote {
			inDoubleQuote = !inDoubleQuote
			sb.WriteByte(ch)
			i++
			continue
		}
		if !inSingleQuote && !inDoubleQuote && ch == '<' {
			j := i + 1
			for j < len(content) && isSpace(content[j]) {
				j++
			}
			if hasBoolAlias(content[j:]) {
				k := j + 4
				if k < len(content) && (isSpace(content[k]) || content[k] == '[') {
					sb.WriteString("<BOOLEAN")
					i = k
					continue
				}
			}
		}
		sb.WriteByte(ch)
		i++
	}
	return sb.String()
}

func hasBoolAlias(s string) bool {
	return len(s) >= 4 && strings.EqualFold(s[:4], "bool")
}

func isSpace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}
