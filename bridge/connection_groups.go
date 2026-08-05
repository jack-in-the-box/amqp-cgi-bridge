package bridge

import (
	"net/url"
	"strings"
)

type ConsumerTarget struct {
	URL   string
	Queue Queue
}

type ConnectionGroup struct {
	URL    string
	Queues []Queue
}

// Declaration order is preserved so log output stays stable across restarts:
// map iteration order in Go is not.
func GroupByURL(targets []ConsumerTarget) []ConnectionGroup {
	groups := make([]ConnectionGroup, 0, len(targets))
	indexByURL := make(map[string]int, len(targets))
	for _, target := range targets {
		if index, seen := indexByURL[target.URL]; seen {
			groups[index].Queues = append(groups[index].Queues, target.Queue)
			continue
		}
		indexByURL[target.URL] = len(groups)
		groups = append(groups, ConnectionGroup{URL: target.URL, Queues: []Queue{target.Queue}})
	}
	return groups
}

// The URL carries the password: only the vhost may reach the logs.
func VhostOf(amqpURL string) string {
	parsed, err := url.Parse(amqpURL)
	if err != nil {
		return "unknown"
	}
	if vhost := strings.TrimPrefix(parsed.Path, "/"); vhost != "" {
		return vhost
	}
	return "/"
}
