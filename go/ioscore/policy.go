package ioscore

import (
	"runtime/debug"
	"sort"
	"strings"
)

const (
	// CoreVersion tracks the shared EwwoNet release line.
	CoreVersion = "2.10.266"

	// MemoryBudgetBytes caps the Go runtime inside iOS PacketTunnelProvider well below
	// Apple's ~50 MB Jetsam extension limit.
	MemoryBudgetBytes int64 = 30 * 1024 * 1024

	// MaxSnapshotBytes bounds the App Group JSON handoff between the host app and extension.
	MaxSnapshotBytes = 128 * 1024

	// MaxSnapshotNodes keeps extension memory deterministic.
	MaxSnapshotNodes = 32
)

var (
	// DefaultBlacklist is strictly forbidden for traffic egress.
	DefaultBlacklist = []string{"RU", "BY", "CN", "IR", "KP"}

	// DefaultPriority countries are sorted first without excluding any non-blacklisted country.
	DefaultPriority = []string{"DE", "NL", "FR", "SE", "US", "GB", "AT", "PL", "JP", "FI"}
)

// ProxyNode is the compact serialized node handed off from the host app via App Group storage.
type ProxyNode struct {
	ID          string  `json:"id"`
	Protocol    string  `json:"protocol"`
	Host        string  `json:"host"`
	Port        int     `json:"port"`
	CountryCode string  `json:"country_code"`
	PingMs      int     `json:"ping_ms"`
	SpeedMbps   float64 `json:"speed_mbps"`
	UploadMbps  float64 `json:"upload_mbps"`
	E2EVerified bool    `json:"e2e_verified"`
}

// NodeSnapshot is written by the SwiftUI host app into group.com.ewwo.ewwonet.
type NodeSnapshot struct {
	Version       string      `json:"version"`
	GeneratedAt   string      `json:"generated_at"`
	YouTubeDesync bool        `json:"youtube_desync"`
	ExtraBanned   []string    `json:"extra_blacklist,omitempty"`
	Nodes         []ProxyNode `json:"nodes"`
}

// RuntimeStatus exposes real measured/loaded state (Zero-Mock: zero random telemetry).
type RuntimeStatus struct {
	Version          string `json:"version"`
	MemoryBudgetMB   int    `json:"memory_budget_mb"`
	NodesLoaded      int    `json:"nodes_loaded"`
	NodesRejected    int    `json:"nodes_rejected"`
	YouTubeDesync    bool   `json:"youtube_desync"`
	SelectedNodeID   string `json:"selected_node_id"`
	SelectedCountry  string `json:"selected_country"`
	PacketEngineLive bool   `json:"packet_engine_live"`
	Note             string `json:"note"`
}

// ApplyMemoryGuard configures Go's soft memory limit and GC aggressiveness for iOS extensions.
func ApplyMemoryGuard() int64 {
	debug.SetGCPercent(25)
	return debug.SetMemoryLimit(MemoryBudgetBytes)
}

func normalizeCC(cc string) string {
	return strings.ToUpper(strings.TrimSpace(cc))
}

func buildBlacklistSet(extra []string) map[string]bool {
	set := make(map[string]bool, len(DefaultBlacklist)+len(extra))
	for _, cc := range DefaultBlacklist {
		set[normalizeCC(cc)] = true
	}
	for _, cc := range extra {
		if n := normalizeCC(cc); n != "" {
			set[n] = true
		}
	}
	return set
}

func priorityRank(cc string) int {
	n := normalizeCC(cc)
	for idx, p := range DefaultPriority {
		if p == n {
			return idx
		}
	}
	return len(DefaultPriority)
}

// YouTubeRUOverlapCountryRank mirrors EwwoNet v2.10.266 soft ordering on YouTube overseas
// fallback without acting as a whitelist.
func YouTubeRUOverlapCountryRank(cc string) int {
	switch normalizeCC(cc) {
	case "DE":
		return 0
	case "CZ", "LV", "LT", "EE", "IL", "AM", "GE", "KZ":
		return 1
	default:
		return 2
	}
}

// IsYouTubeDomain reports whether host belongs to YouTube web or GoogleVideo media CDNs.
func IsYouTubeDomain(host string) bool {
	h := strings.Trim(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), "."), "[]")
	return h == "youtube.com" || strings.HasSuffix(h, ".youtube.com") ||
		h == "youtu.be" || strings.HasSuffix(h, ".youtu.be") ||
		h == "googlevideo.com" || strings.HasSuffix(h, ".googlevideo.com")
}

// FilterAndRankNodes strips blacklisted countries and invalid entries while keeping ALL
// other non-blacklisted countries eligible (strict Zero-Whitelist mandate).
func FilterAndRankNodes(nodes []ProxyNode, extraBlacklist []string, forYouTube bool) (accepted []ProxyNode, rejected int) {
	banned := buildBlacklistSet(extraBlacklist)
	accepted = make([]ProxyNode, 0, len(nodes))
	for _, n := range nodes {
		cc := normalizeCC(n.CountryCode)
		if n.Host == "" || n.Port <= 0 || n.Port > 65535 || cc == "" || banned[cc] {
			rejected++
			continue
		}
		n.CountryCode = cc
		accepted = append(accepted, n)
	}
	sort.SliceStable(accepted, func(i, j int) bool {
		a, b := accepted[i], accepted[j]
		if a.E2EVerified != b.E2EVerified {
			return a.E2EVerified
		}
		if forYouTube {
			if ra, rb := YouTubeRUOverlapCountryRank(a.CountryCode), YouTubeRUOverlapCountryRank(b.CountryCode); ra != rb {
				return ra < rb
			}
		} else {
			if pa, pb := priorityRank(a.CountryCode), priorityRank(b.CountryCode); pa != pb {
				return pa < pb
			}
		}
		if a.SpeedMbps != b.SpeedMbps {
			return a.SpeedMbps > b.SpeedMbps
		}
		if a.PingMs != b.PingMs {
			if a.PingMs <= 0 {
				return false
			}
			if b.PingMs <= 0 {
				return true
			}
			return a.PingMs < b.PingMs
		}
		return a.ID < b.ID
	})
	if len(accepted) > MaxSnapshotNodes {
		rejected += len(accepted) - MaxSnapshotNodes
		accepted = accepted[:MaxSnapshotNodes]
	}
	return accepted, rejected
}
