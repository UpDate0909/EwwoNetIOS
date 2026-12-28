package ioscore

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

// ErrPacketEngineNotLinked is returned until the macOS build links NEPacketTunnelFlow
// packet I/O to EwwoNet's full transport/gVisor stack inside EwwoCore.xcframework.
var ErrPacketEngineNotLinked = errors.New("ioscore: NEPacketTunnelFlow packet engine must be linked and signed on macOS/Xcode")

type runtimeState struct {
	mu            sync.RWMutex
	configured    bool
	youtubeDesync bool
	nodes         []ProxyNode
	rejected      int
	extraBanned   []string
}

var state runtimeState

// ConfigureRuntime applies the 30 MiB soft memory guard suitable for iOS NetworkExtension.
func ConfigureRuntime() int64 {
	state.mu.Lock()
	state.configured = true
	state.mu.Unlock()
	return ApplyMemoryGuard()
}

// Version returns the shared EwwoNet version string.
func Version() string {
	return CoreVersion
}

// LoadNodeSnapshotJSON validates, enforces the 128 KiB / 32-node extension budget,
// strips blacklisted countries, and keeps all other countries eligible (Zero-Whitelist).
func LoadNodeSnapshotJSON(rawJSON string) (string, error) {
	if len(rawJSON) > MaxSnapshotBytes {
		return "", fmt.Errorf("ioscore: snapshot exceeds %d bytes budget (%d bytes)", MaxSnapshotBytes, len(rawJSON))
	}
	var snap NodeSnapshot
	if err := json.Unmarshal([]byte(rawJSON), &snap); err != nil {
		return "", fmt.Errorf("ioscore: invalid snapshot json: %w", err)
	}
	accepted, rejected := FilterAndRankNodes(snap.Nodes, snap.ExtraBanned, false)
	state.mu.Lock()
	state.nodes = accepted
	state.rejected = rejected
	state.extraBanned = append([]string(nil), snap.ExtraBanned...)
	state.youtubeDesync = snap.YouTubeDesync
	state.configured = true
	state.mu.Unlock()
	return StatusJSON()
}

// SelectNodeForDomainJSON returns the best eligible node JSON for domain, using DE and
// RU/EU-overlap preference on YouTube domains and strict blacklist filtering everywhere.
func SelectNodeForDomainJSON(domain string) (string, error) {
	state.mu.RLock()
	nodes := append([]ProxyNode(nil), state.nodes...)
	extra := append([]string(nil), state.extraBanned...)
	state.mu.RUnlock()

	if len(nodes) == 0 {
		return "", errors.New("ioscore: no eligible nodes loaded")
	}
	ranked, _ := FilterAndRankNodes(nodes, extra, IsYouTubeDomain(domain))
	if len(ranked) == 0 {
		return "", errors.New("ioscore: no eligible non-blacklisted node available")
	}
	b, err := json.Marshal(ranked[0])
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ValidatePacketEngineReady honestly reports that NEPacketTunnelFlow transport wiring
// requires compilation and signing on macOS with a paid NetworkExtension entitlement.
func ValidatePacketEngineReady() error {
	return ErrPacketEngineNotLinked
}

// StatusJSON returns real current runtime state with zero simulated telemetry.
func StatusJSON() (string, error) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	st := RuntimeStatus{
		Version:          CoreVersion,
		MemoryBudgetMB:   int(MemoryBudgetBytes / (1024 * 1024)),
		NodesLoaded:      len(state.nodes),
		NodesRejected:    state.rejected,
		YouTubeDesync:    state.youtubeDesync,
		PacketEngineLive: false,
		Note:             "Готово к сборке EwwoCore.xcframework на macOS; реальный пакетный туннель требует macOS/Xcode и платный Apple Developer entitlement NetworkExtension.",
	}
	if len(state.nodes) > 0 {
		st.SelectedNodeID = state.nodes[0].ID
		st.SelectedCountry = state.nodes[0].CountryCode
	}
	b, err := json.Marshal(st)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
