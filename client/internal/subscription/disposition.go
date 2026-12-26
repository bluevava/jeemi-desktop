package subscription

import (
	"mime"
	"net/url"
	"strings"
)

// Read each parameter independently. A broken filename* must not shadow a
// valid plain filename, and a semicolon inside a quoted name is not a separator.
func dispositionName(header string) string {
	if len(header) > 8192 {
		return ""
	}
	var fallback string
	for header != "" {
		var field string
		field, header = nextDispositionField(header)
		key, raw, ok := strings.Cut(field, "=")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if key != "filename" && key != "filename*" {
			continue
		}
		value := strings.TrimSpace(raw)
		if strings.HasPrefix(value, "\"") {
			_, params, err := mime.ParseMediaType("attachment; filename=" + value)
			if err != nil {
				continue
			}
			value = params["filename"]
		}
		if key == "filename*" {
			if charset, tail, found := strings.Cut(value, "'"); found {
				if charset != "" && !strings.EqualFold(charset, "utf-8") {
					continue
				}
				_, value, ok = strings.Cut(tail, "'")
				if !ok {
					continue
				}
			}
			decoded, err := url.PathUnescape(value)
			if err != nil {
				continue
			}
			value = decoded
		}
		if strings.ContainsAny(value, "/\\:") || strings.Trim(value, " .") == "" {
			continue
		}
		name := cleanSuggestedName(value)
		if name == "" {
			continue
		}
		if key == "filename*" {
			return name
		}
		if fallback == "" {
			fallback = name
		}
	}
	return fallback
}

func nextDispositionField(value string) (string, string) {
	quoted, escaped := false, false
	for i, c := range value {
		switch {
		case escaped:
			escaped = false
		case quoted && c == '\\':
			escaped = true
		case c == '"':
			quoted = !quoted
		case c == ';' && !quoted:
			return value[:i], value[i+1:]
		}
	}
	return value, ""
}
