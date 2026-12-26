package chainproxy

import (
	"strings"

	"jeemi/internal/subscriptionformat"
)

func normalizeImport(raw []byte) (subscriptionformat.Result, error) {
	text := strings.TrimLeft(string(raw), "\ufeff")
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	start := 0
	for line := range strings.Lines(text) {
		if s := strings.TrimSpace(line); s != "" && !strings.HasPrefix(s, "#") {
			break
		}
		start += len(line)
	}
	prefix, list := text[:start], text[start:]
	first, _ := listIndent(list)
	if strings.HasPrefix(first, `\- `) {
		list = unescapeList(list)
	} else if !strings.HasPrefix(first, "- ") && !strings.HasPrefix(first, "-\n") {
		result, err := subscriptionformat.Normalize(raw)
		if err == nil || !strings.HasPrefix(first, "[") {
			return result, err // Includes Surge profiles starting with [Proxy].
		}
	}

	result, err := normalizeList(prefix + list)
	if err != nil {
		if n := missingListIndent(list); n > 0 {
			return normalizeList(prefix + strings.Repeat(" ", n) + list)
		}
	}
	return result, err
}

// Wrap block lists before URI detection, preserving relative indentation and
// applying the normal document limits even when a field contains a URI.
func normalizeList(list string) (subscriptionformat.Result, error) {
	input := "proxies:\n  " + strings.ReplaceAll(list, "\n", "\n  ")
	result, err := subscriptionformat.Normalize([]byte(input))
	if err == nil && result.Report.Format != "mihomo" {
		// A bad YAML batch must not silently become a partial URI import.
		return subscriptionformat.Result{}, failure("invalid_nodes")
	}
	return result, err
}

// Selecting from the first dash can omit just that line's leading spaces.
// Align it with the next item or align its first key with the other fields.
func missingListIndent(list string) int {
	first, rest, found := strings.Cut(list, "\n")
	item := strings.TrimLeft(first, " ")
	if !found || !strings.HasPrefix(item, "- ") {
		return 0
	}
	dashColumn := len(first) - len(item)
	keyColumn := len(first) - len(strings.TrimLeft(item[1:], " "))
	missing := 0
	for line := range strings.SplitSeq(rest, "\n") {
		field := strings.TrimLeft(line, " ")
		if field == "" || strings.HasPrefix(field, "#") {
			continue
		}
		column := keyColumn
		if strings.HasPrefix(field, "- ") {
			column = dashColumn
		}
		gap := len(line) - len(field) - column
		if gap <= 0 {
			return 0
		}
		if missing == 0 || gap < missing {
			missing = gap
		}
	}
	return missing
}

func listIndent(line string) (string, int) {
	for n := 0; ; n++ {
		switch {
		case strings.HasPrefix(line, " "):
			line = line[1:]
		case strings.HasPrefix(line, "&#x20;"):
			line = line[len("&#x20;"):]
		default:
			return line, n
		}
	}
}

// Only a Markdown-escaped list marker opts into this clipboard format.
// Leave YAML escapes and entity-like text inside credentials alone.
func unescapeList(list string) string {
	if first, _, _ := strings.Cut(list, "\n"); strings.HasSuffix(first, `\`) {
		list = strings.ReplaceAll(list, "\\\n", "\n")
	}
	dots := strings.NewReplacer(`\\`, `\\`, `\.`, ".")
	var out strings.Builder
	out.Grow(len(list))
	for raw := range strings.Lines(list) {
		line, indent := listIndent(raw)
		out.WriteString(strings.Repeat(" ", indent))
		if strings.HasPrefix(line, `\- `) {
			line = line[1:]
			if strings.HasPrefix(line, `- name: "`) {
				line = dots.Replace(line)
			}
		}
		out.WriteString(line)
	}
	return out.String()
}
