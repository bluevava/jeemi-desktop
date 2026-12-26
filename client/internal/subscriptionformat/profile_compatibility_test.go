package subscriptionformat

import (
	"encoding/base64"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestRemoteProfileBodyBoundaries(t *testing.T) {
	for _, text := range []string{
		"proxy-providers: {}\n", "proxies: []\n", "mode: rule\n", "rules: [MATCH,DIRECT]\n",
		"vendor: &refs []\nproxies: *refs\n", "proxies:\nproxy-providers: {}\n",
		"vendor: &item {type: inline, payload: []}\nproxy-providers: {nodes: *item}\n",
		"proxies: [{type: future, x-vendor: enabled}]\nrules: ['MATCH,DIRECT']\n",
	} {
		r, err := NormalizeRemote([]byte("\ufeff\ufeff" + text))
		if err != nil || string(r.Contents) != text {
			t.Errorf("valid profile rejected or modified %v", err)
		}
	}
	for _, text := range []string{
		"{}", "detail: private-fixture", "error: true\nmode: rule", "proxies: expired",
		"proxy-providers: []", "proxies: null", "proxy-groups: {}", "rules: invalid",
		"proxies: [expired]", "proxy-providers: {nodes: false}", "proxy-groups: [1]", "rules: [{}]",
		"<!DOCTYPE html>\n<body>\ntrojan://fixture@node.example.invalid:443#NotANode\n</body>",
		base64.StdEncoding.EncodeToString([]byte("description: |\n  trojan://fixture@node.example.invalid:443#NotANode\n")),
	} {
		if _, err := NormalizeRemote([]byte(text)); err == nil || strings.Contains(err.Error(), "fixture") {
			t.Error("invalid response accepted or leaked")
		}
	}
	if r, err := Normalize([]byte("x-vendor: 1\n")); err != nil || string(r.Contents) != "x-vendor: 1\n" {
		t.Fatal("remote-only rejection leaked into local native parsing")
	}
}

func TestVMessShareTransportConversions(t *testing.T) {
	makeURI := func(fields string) string {
		body := `{"v":"2","id":"` + testUUID + `","add":"node.example.invalid","port":"443","aid":0,` + fields + `}`
		return "vmess://" + base64.RawURLEncoding.EncodeToString([]byte(body))
	}
	grpc := makeURI(`"net":"grpc","type":"gun","path":"service-A","tls":true,"allowInsecure":false,"alpn":["h2"]`) + "#Name%20A"
	http := makeURI(`"net":"tcp","type":"http","host":"cdn.example.invalid","path":"/video"`)
	bad := makeURI(`"net":"grpc","path":"one","serviceName":"other"`)
	body := grpc + "\r" + http + "\r" + bad
	for _, input := range []string{body, base64.StdEncoding.EncodeToString([]byte("\ufeff" + body))} {
		r := normalize(t, input)
		if r.Report.ProxyCount != 2 || r.Report.SkippedNodes != 1 || r.Report.Diagnostics[0].Line != 3 {
			t.Fatalf("incorrect report %+v", r.Report)
		}
		got := proxy(t, r, 0)
		if got["name"] != "Name A" || got["tls"] != true || got["skip-cert-verify"] != false || !reflect.DeepEqual(got["alpn"], []any{"h2"}) || !reflect.DeepEqual(got["grpc-opts"], map[string]any{"grpc-service-name": "service-A"}) {
			t.Fatal("lost gRPC, name or TLS options")
		}
		got = proxy(t, r, 1)
		if got["network"] != "http" || !reflect.DeepEqual(got["http-opts"], map[string]any{"headers": map[string]any{"Host": []any{"cdn.example.invalid"}}, "path": []any{"/video"}}) {
			t.Fatal("HTTP transport mismatch")
		}
	}
}

func TestSIP002TypedPluginOptions(t *testing.T) {
	prefix := "ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:fixture")) + "@node.example.invalid:443/?plugin="
	obfs := prefix + url.QueryEscape("obfs-local;obfs=http;obfs-host=cdn.example.invalid") + "#A"
	ws := prefix + url.QueryEscape(`v2ray-plugin;tls;host=cdn.example.invalid;path=/a\;b;mux=0`) + "#B"
	conflict := prefix + url.QueryEscape("simple-obfs;obfs=tls") + "&plugin-opts=" + url.QueryEscape(`{"mode":"http"}`)
	bad := prefix + url.QueryEscape("v2ray-plugin;mode=quic;tls")
	unknown := prefix + url.QueryEscape("obfs-local;obfs=tls;private-fixture=x")
	r := normalize(t, strings.Join([]string{obfs, conflict, ws, bad, unknown}, "\n"))
	if r.Report.ProxyCount != 2 || r.Report.SkippedNodes != 3 {
		t.Fatalf("unexpected plugin report %+v", r.Report)
	}
	a, b := proxy(t, r, 0), proxy(t, r, 1)
	if a["plugin"] != "obfs" || !reflect.DeepEqual(a["plugin-opts"], map[string]any{"mode": "http", "host": "cdn.example.invalid"}) {
		t.Fatal("simple obfs options lost")
	}
	if b["plugin"] != "v2ray-plugin" || !reflect.DeepEqual(b["plugin-opts"], map[string]any{"mode": "websocket", "tls": true, "host": "cdn.example.invalid", "path": "/a;b", "mux": false}) {
		t.Fatal("WebSocket options lost")
	}
	if strings.Contains(string(r.Contents), "private-fixture") {
		t.Fatal("unknown option became a native field")
	}
}
