package subscriptionformat

import (
	"bytes"
	"strings"

	"gopkg.in/yaml.v3"
)

func stripBOM(raw []byte) []byte {
	return bytes.TrimLeft(raw, "\ufeff")
}

func subscriptionLines(b []byte) string {
	text := strings.TrimSpace(string(b))
	if strings.Contains(text, "\r") {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	}
	return text
}

func looksHTML(text string) bool {
	// Reject sign-in pages even when a line in the page resembles a node.
	if !strings.HasPrefix(text, "<") {
		return false
	}
	prefix := strings.ToLower(text[:min(len(text), 32)])
	for _, tag := range []string{"<!doctype", "<!--", "<?xml", "<html", "<head", "<title", "<body", "<script", "<form", "<div"} {
		if strings.HasPrefix(prefix, tag) {
			return true
		}
	}
	return false
}

func resolvedNode(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode {
		return n.Alias // The restricted YAML parser has checked the target.
	}
	return n
}

// Check only the container and item shapes. Protocol support and the contents
// of each object are still handled by the normal configuration pipeline.
func validRemoteSection(name string, value *yaml.Node) bool {
	container, item := yaml.SequenceNode, yaml.MappingNode
	start, step := 0, 1
	switch name {
	case "proxy-providers", "rule-providers":
		container, start, step = yaml.MappingNode, 1, 2
	case "rules":
		item = yaml.ScalarNode
	}
	if value.Kind != container {
		return false
	}
	for i := start; i < len(value.Content); i += step {
		if resolvedNode(value.Content[i]).Kind != item {
			return false
		}
	}
	return true
}

func validateNativeDocument(root *yaml.Node, remote bool) error {
	var native, foreign, profile, source bool
	for i := 0; i < len(root.Content); i += 2 {
		name, value := root.Content[i].Value, resolvedNode(root.Content[i+1])
		switch name {
		case "proxies", "proxy-providers", "proxy-groups", "rules", "rule-providers":
			native = true
			if !remote || value.ShortTag() == "!!null" {
				continue
			}
			if !validRemoteSection(name, value) {
				return failure("invalid_native", 0, "")
			}
			profile = true
			if name == "proxies" || name == "proxy-providers" {
				source = true
			}
		case "mode":
			native = true
			// Jeemi also accepts minimal native mode/routing configurations
			// which can acquire nodes through a locally bound script.
			if value.Kind == yaml.ScalarNode && oneOf(strings.ToLower(value.Value), "rule", "direct", "global") {
				profile = true
			}
		case "mixed-port", "port", "socks-port":
			native = true
		case "outbounds", "inbounds", "entryDns", "brandCode", "error", "code", "message", "status", "success":
			foreign = true
		}
	}
	if (!native && foreign) || (remote && (!profile || (foreign && !source))) {
		return failure("unsupported_format", 0, "")
	}
	return nil
}
