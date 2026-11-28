package core

import (
	"sort"
	"sync/atomic"

	"github.com/metacubex/mihomo/config"
)

// Moves traffic off a frozen server port to the profile's other entry by itself.
const autoGroupName = "Авто"

var autoGroup atomic.Pointer[AutoGroupOptions]

// Listed first, it is selected unless the user picked another entry.
func injectAutoGroup(raw *config.RawConfig) {
	options := autoGroup.Load()
	if options == nil || !options.Enable {
		return
	}
	networks := make(map[string]string, len(raw.Proxy))
	for _, proxy := range raw.Proxy {
		name, _ := proxy["name"].(string)
		network, _ := proxy["network"].(string)
		networks[name] = network
	}
	for _, group := range raw.ProxyGroup {
		if group["name"] == autoGroupName {
			return
		}
	}
	if _, taken := networks[autoGroupName]; taken {
		return
	}
	for _, group := range raw.ProxyGroup {
		if group["type"] != "select" {
			continue
		}
		members, _ := group["proxies"].([]any)
		var proxies []any
		for _, member := range members {
			if name, ok := member.(string); ok {
				if _, isProxy := networks[name]; isProxy {
					proxies = append(proxies, name)
				}
			}
		}
		if len(proxies) < 2 {
			continue
		}
		sort.SliceStable(proxies, func(i, j int) bool {
			first := func(name any) bool {
				return (networks[name.(string)] == "xhttp") == options.XHTTPFirst
			}
			return first(proxies[i]) && !first(proxies[j])
		})
		group["proxies"] = append([]any{autoGroupName}, members...)
		raw.ProxyGroup = append(raw.ProxyGroup, map[string]any{
			"name":             autoGroupName,
			"type":             "fallback",
			"proxies":          proxies,
			"url":              currentTestURL(),
			"interval":         options.Interval,
			"timeout":          options.Timeout,
			"max-failed-times": options.MaxFailedTimes,
			"return-after":     options.ReturnAfter,
			"lazy":             false,
		})
		return
	}
}
