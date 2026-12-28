package ioscore

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBlacklistPriorityAndZeroWhitelist(t *testing.T) {
	nodes := []ProxyNode{
		{ID: "ru_1", Protocol: "vless", Host: "1.1.1.1", Port: 443, CountryCode: "RU", E2EVerified: true, SpeedMbps: 99, PingMs: 10},
		{ID: "by_1", Protocol: "vless", Host: "1.1.1.2", Port: 443, CountryCode: "BY", E2EVerified: true, SpeedMbps: 99, PingMs: 10},
		{ID: "cn_1", Protocol: "vless", Host: "1.1.1.3", Port: 443, CountryCode: "CN", E2EVerified: true, SpeedMbps: 99, PingMs: 10},
		{ID: "ir_1", Protocol: "vless", Host: "1.1.1.4", Port: 443, CountryCode: "IR", E2EVerified: true, SpeedMbps: 99, PingMs: 10},
		{ID: "kp_1", Protocol: "vless", Host: "1.1.1.5", Port: 443, CountryCode: "KP", E2EVerified: true, SpeedMbps: 99, PingMs: 10},
		{ID: "br_1", Protocol: "vless", Host: "2.2.2.1", Port: 443, CountryCode: "BR", E2EVerified: true, SpeedMbps: 25, PingMs: 180},
		{ID: "ch_1", Protocol: "vless", Host: "2.2.2.2", Port: 443, CountryCode: "CH", E2EVerified: true, SpeedMbps: 40, PingMs: 45},
		{ID: "cz_1", Protocol: "vless", Host: "2.2.2.3", Port: 443, CountryCode: "CZ", E2EVerified: true, SpeedMbps: 22, PingMs: 55},
		{ID: "de_1", Protocol: "vless", Host: "2.2.2.4", Port: 443, CountryCode: "DE", E2EVerified: true, SpeedMbps: 20, PingMs: 60},
	}

	got, rejected := FilterAndRankNodes(nodes, nil, false)
	if rejected != 5 || len(got) != 4 {
		t.Fatalf("expected 5 blacklisted rejected and 4 accepted, got rejected=%d len=%d", rejected, len(got))
	}
	if got[0].ID != "de_1" {
		t.Fatalf("expected priority DE node first for general traffic, got %s", got[0].ID)
	}

	// YouTube soft preference: DE > CZ > CH/BR (non-blacklisted countries still kept).
	ytGot, _ := FilterAndRankNodes(nodes, nil, true)
	if ytGot[0].ID != "de_1" || ytGot[1].ID != "cz_1" {
		t.Fatalf("expected [de_1, cz_1] first for YouTube fallback, got [%s, %s]", ytGot[0].ID, ytGot[1].ID)
	}

	// Zero-Whitelist fail-safe: only BR exists -> must still be returned.
	onlyBR, rejBR := FilterAndRankNodes([]ProxyNode{{ID: "br_only", Protocol: "socks5", Host: "2.2.2.9", Port: 1080, CountryCode: "BR", E2EVerified: true}}, nil, true)
	if rejBR != 0 || len(onlyBR) != 1 || onlyBR[0].ID != "br_only" {
		t.Fatalf("Zero-Whitelist violated: br_only dropped (rej=%d got=%+v)", rejBR, onlyBR)
	}
}

func TestBridgeSnapshotBudgetAndStatus(t *testing.T) {
	ConfigureRuntime()

	oversized := `{"nodes":[` + strings.Repeat(" ", MaxSnapshotBytes) + `]}`
	if _, err := LoadNodeSnapshotJSON(oversized); err == nil {
		t.Fatal("expected oversized App Group snapshot to be rejected")
	}

	snap := NodeSnapshot{
		Version:       CoreVersion,
		YouTubeDesync: true,
		Nodes: []ProxyNode{
			{ID: "ch_fast", Protocol: "vless", Host: "198.51.100.1", Port: 443, CountryCode: "CH", E2EVerified: true, SpeedMbps: 40, PingMs: 40},
			{ID: "de_ok", Protocol: "vless", Host: "198.51.100.2", Port: 443, CountryCode: "DE", E2EVerified: true, SpeedMbps: 22, PingMs: 55},
			{ID: "by_bad", Protocol: "vless", Host: "198.51.100.3", Port: 443, CountryCode: "BY", E2EVerified: true, SpeedMbps: 99, PingMs: 10},
		},
	}
	raw, _ := json.Marshal(snap)
	statusRaw, err := LoadNodeSnapshotJSON(string(raw))
	if err != nil {
		t.Fatalf("LoadNodeSnapshotJSON: %v", err)
	}
	var st RuntimeStatus
	if err := json.Unmarshal([]byte(statusRaw), &st); err != nil {
		t.Fatalf("unmarshal status: %v", err)
	}
	if st.NodesLoaded != 2 || st.NodesRejected != 1 || st.MemoryBudgetMB != 30 || st.PacketEngineLive {
		t.Fatalf("unexpected status: %+v", st)
	}

	nodeRaw, err := SelectNodeForDomainJSON("www.youtube.com")
	if err != nil {
		t.Fatalf("SelectNodeForDomainJSON: %v", err)
	}
	var chosen ProxyNode
	if err := json.Unmarshal([]byte(nodeRaw), &chosen); err != nil {
		t.Fatalf("unmarshal node: %v", err)
	}
	if chosen.ID != "de_ok" {
		t.Fatalf("expected DE selected for YouTube, got %+v", chosen)
	}
	if err := ValidatePacketEngineReady(); err != ErrPacketEngineNotLinked {
		t.Fatalf("expected ErrPacketEngineNotLinked, got %v", err)
	}
}
