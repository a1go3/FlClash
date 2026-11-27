package core

import (
	"testing"

	"github.com/metacubex/mihomo/config"
)

func autoGroupProfile() *config.RawConfig {
	raw := config.DefaultRawConfig()
	raw.Proxy = []map[string]any{
		{"name": "Hetzner", "type": "vless", "network": "tcp"},
		{"name": "XHTTP", "type": "vless", "network": "xhttp"},
	}
	raw.ProxyGroup = []map[string]any{
		{"name": "PROXY", "type": "select", "proxies": []any{"Hetzner", "XHTTP", "DIRECT"}},
	}
	return raw
}

func useAutoGroup(t *testing.T, options *AutoGroupOptions) {
	autoGroup.Store(options)
	t.Cleanup(func() { autoGroup.Store(nil) })
}

func TestAutoGroupLeadsTheSelectGroupWithXHTTPFirst(t *testing.T) {
	useAutoGroup(t, &AutoGroupOptions{
		Enable: true, XHTTPFirst: true, Interval: 60, Timeout: 5000, MaxFailedTimes: 2, ReturnAfter: 3,
	})
	raw := autoGroupProfile()

	injectAutoGroup(raw)

	if got := raw.ProxyGroup[0]["proxies"]; !equalNames(got, "Авто", "Hetzner", "XHTTP", "DIRECT") {
		t.Fatalf("select group = %v", got)
	}
	auto := raw.ProxyGroup[1]
	if auto["type"] != "fallback" || !equalNames(auto["proxies"], "XHTTP", "Hetzner") {
		t.Fatalf("auto group = %v", auto)
	}
	if auto["return-after"] != 3 || auto["max-failed-times"] != 2 || auto["interval"] != 60 {
		t.Fatalf("auto group checks = %v", auto)
	}
}

func TestAutoGroupCanPutTheMainProfileFirst(t *testing.T) {
	useAutoGroup(t, &AutoGroupOptions{Enable: true})
	raw := autoGroupProfile()

	injectAutoGroup(raw)

	if got := raw.ProxyGroup[1]["proxies"]; !equalNames(got, "Hetzner", "XHTTP") {
		t.Fatalf("auto group = %v", got)
	}
}

func TestAutoGroupNeedsTwoProxiesAndTheSetting(t *testing.T) {
	raw := autoGroupProfile()
	injectAutoGroup(raw)
	if len(raw.ProxyGroup) != 1 {
		t.Fatal("added without the setting")
	}

	useAutoGroup(t, &AutoGroupOptions{Enable: true})
	raw.ProxyGroup[0]["proxies"] = []any{"Hetzner", "DIRECT"}
	injectAutoGroup(raw)
	if len(raw.ProxyGroup) != 1 {
		t.Fatal("added over a single proxy")
	}
}

func equalNames(value any, names ...string) bool {
	list, _ := value.([]any)
	if len(list) != len(names) {
		return false
	}
	for i, name := range names {
		if list[i] != name {
			return false
		}
	}
	return true
}
