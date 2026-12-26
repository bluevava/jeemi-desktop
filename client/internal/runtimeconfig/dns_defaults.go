package runtimeconfig

import (
	_ "embed"
	"encoding/json"
)

// 与浏览器开发预览共用的列表。已保存的配置仍按其结构版本解释缺省字段。
//
//go:embed fake_ip_filter.json
var defaultDNSFakeIPFilterJSON []byte

//go:embed nameservers.json
var defaultDNSNameserversJSON []byte

var (
	defaultDNSFakeIPFilter = mustDNSList("fake-ip-filter", defaultDNSFakeIPFilterJSON)
	defaultDNSNameservers  = mustDNSList("nameserver", defaultDNSNameserversJSON)
)

func mustDNSList(name string, data []byte) []string {
	var values []string
	if err := json.Unmarshal(data, &values); err != nil {
		panic("invalid built-in " + name + ": " + err.Error())
	}
	return values
}
