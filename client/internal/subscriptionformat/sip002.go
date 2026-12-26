package subscriptionformat

import "strings"

// SIP002 carries a SIP003 plugin and its options in a single, URI-escaped
// value. URL decoding has already happened. Only map options with a matching
// mihomo representation; never interpret a plugin name as an executable.
func mergeSIP002(node map[string]any, raw string, line int) error {
	fail := func() error { return failure("invalid_field", line, "plugin") }
	if !validText(raw, maxFieldBytes) {
		return fail()
	}
	parts := pluginParts(raw)
	if len(parts) < 2 {
		return fail()
	}
	plugin := parts[0]
	switch plugin {
	case "obfs-local", "simple-obfs", "obfs":
		plugin = "obfs"
	case "v2ray-plugin":
	default:
		return fail()
	}
	options := map[string]any{}
	for _, part := range parts[1:] {
		if part == "" {
			continue
		}
		key, value, paired := strings.Cut(part, "=")
		var parsed any = value
		switch plugin {
		case "obfs":
			switch key {
			case "obfs", "mode":
				key = "mode"
				if !oneOf(value, "http", "tls") {
					return fail()
				}
			case "obfs-host", "host":
				key = "host"
				if value == "" {
					return fail()
				}
			default:
				return fail()
			}
		case "v2ray-plugin":
			switch key {
			case "mode":
				if value != "websocket" {
					return fail()
				}
			case "host":
				if value == "" {
					return fail()
				}
			case "path":
				if !strings.HasPrefix(value, "/") {
					return fail()
				}
			case "tls", "mux", "skip-cert-verify":
				if !paired {
					value = "true"
				}
				flag, ok := normalizeField(value, "bool")
				if !ok {
					return fail()
				}
				parsed = flag
			default:
				return fail()
			}
		}
		if !mergeNativeField(options, key, parsed) {
			return failure("conflicting_alias", line, "plugin")
		}
	}
	if plugin == "v2ray-plugin" {
		options["mode"] = "websocket"
	}
	if plugin == "obfs" && options["mode"] == nil {
		return fail()
	}
	if !mergeNativeField(node, "plugin", plugin) || !mergeNativeField(node, "plugin-opts", options) {
		return failure("conflicting_alias", line, "plugin")
	}
	return nil
}

func pluginParts(raw string) []string {
	var parts []string
	var current strings.Builder
	escaped := false
	for _, r := range raw {
		switch {
		case escaped:
			if !strings.ContainsRune(`\;:=`, r) {
				return nil
			}
			current.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == ';':
			parts = append(parts, current.String())
			current.Reset()
		default:
			current.WriteRune(r)
		}
	}
	if escaped {
		return nil
	}
	return append(parts, current.String())
}
