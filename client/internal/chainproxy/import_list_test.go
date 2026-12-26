package chainproxy

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"jeemi/internal/subscriptionformat"
)

func TestCopiedAnyTLSList(t *testing.T) {
	const entry = `  - name: "%s"
    type: "anytls"
    server: "192.0.2.10"
    port: 8443
    password: "fixture-%d&#x20;\\.end"
    sni: "tls.example.invalid"
    udp: true
    fingerprint: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    idle-session-check-interval: 30
    idle-session-timeout: 30
    min-idle-session: 0
    alpn: ["h2", "http/1.1"]
    client-fingerprint: "chrome"`
	names := []string{"🇭🇰Sample.hk.1.09x", "🇺🇸Sample.us.1.09x", "🇸🇬Sample.sg.1.09x", "🇹🇼Sample.tw.2x"}
	var entries []string
	for i, name := range names {
		entries = append(entries, fmt.Sprintf(entry, name, i))
	}
	list := strings.Join(entries, "\n")
	var want []map[string]any
	if err := yaml.Unmarshal([]byte(list), &want); err != nil {
		t.Fatal(err)
	}
	escaped := strings.NewReplacer("\n ", "\\\n&#x20;", "- name:", `\- name:`, ".tw.2x", `.tw\.2x`).Replace(strings.TrimSpace(list))
	for name, input := range map[string]string{
		"full configuration":   "proxies:\n" + list,
		"flush left":           strings.ReplaceAll(strings.TrimSpace(list), "\n  ", "\n"),
		"preserved indent":     list,
		"first indent missing": strings.TrimSpace(list),
		"comment and CRLF":     "\ufeff\ufeff# nodes\r\n\r\n" + strings.ReplaceAll(list, "\n", "\r\n"),
		"chat escapes":         escaped,
		"chat indent":          "&#x20; " + escaped,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Parse([]byte(input), "")
			if err != nil {
				t.Fatal(err)
			}
			if got.Report.Format != "mihomo" || got.Report.ProxyCount != len(names) || got.Report.SkippedNodes != 0 || len(got.Nodes) != len(names) {
				t.Fatal("incomplete YAML import")
			}
			for i, node := range got.Nodes {
				var fields map[string]any
				if err := yaml.Unmarshal([]byte(node.YAML), &fields); err != nil || node.Name != names[i] || node.Type != "anytls" || !reflect.DeepEqual(fields, want[i]) {
					t.Fatalf("fields changed for node %d", i)
				}
			}
		})
	}
	single, err := Parse([]byte(strings.TrimSpace(entries[0])), "")
	if err != nil || len(single.Nodes) != 1 || single.Nodes[0].Name != names[0] {
		t.Fatal("could not import a single copied item", err)
	}
	if _, err := subscriptionformat.NormalizeRemote([]byte(list)); err == nil {
		t.Fatal("ordinary remote profile validation accepted a bare list")
	}
}

func TestCopiedListKeepsLiteralValues(t *testing.T) {
	const list = `- name: "Exit\\.1"
    type: anytls
    server: 192.0.2.10
    port: 443
    password: fixture&#x20;\
    alpn:
      - h2
      - http/1.1
    note: |-
      anytls://fixture@node.example.invalid:443#Example`
	for _, input := range []string{list, `\` + list, `\` + strings.ReplaceAll(list, "\n", "\\\n")} {
		got, err := Parse([]byte(input), "")
		if err != nil || len(got.Nodes) != 1 || got.Nodes[0].Name != `Exit\.1` {
			t.Fatal("the YAML node was replaced by an embedded URI or renamed", err)
		}
		var fields map[string]any
		if err := yaml.Unmarshal([]byte(got.Nodes[0].YAML), &fields); err != nil {
			t.Fatal(err)
		}
		if fields["password"] != `fixture&#x20;\` || fields["note"] != "anytls://fixture@node.example.invalid:443#Example" || !reflect.DeepEqual(fields["alpn"], []any{"h2", "http/1.1"}) {
			t.Fatal("literal text or nested list changed")
		}
	}
}

func TestCopiedListValidation(t *testing.T) {
	const first = `- name: B
    type: anytls
    server: 192.0.2.10
    port: 443
    password: private-fixture
`
	for name, suffix := range map[string]string{
		"repeated key":    "    port: 1234",
		"duplicate name":  "  - {name: B, type: socks5, server: 192.0.2.2, port: 1080}",
		"bad second node": "  - {name: C, type: socks5, server: 192.0.2.2, port: 0}",
		"second document": "---\nproxies: []",
		"mixed URI":       landingURI,
		"bad escape in password": `  - name: C
    type: anytls
    server: 192.0.2.20
    port: 443
    password: "invalid\.escape"`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Parse([]byte(first+suffix), "")
			if err == nil || len(got.Nodes) != 0 || strings.Contains(err.Error(), "private-fixture") {
				t.Fatal("invalid batch imported or exposed a credential")
			}
		})
	}
}
