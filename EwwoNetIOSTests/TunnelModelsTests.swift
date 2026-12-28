import XCTest
@testable import EwwoNetIOS

final class TunnelModelsTests: XCTestCase {
    func testEligibleNodesFiltersBlacklistAndKeepsOtherCountries() {
        let snap = NodeSnapshotDTO(
            version: AppGroupConfig.version,
            generatedAt: "2026-12-28T00:00:00Z",
            youtubeDesync: true,
            extraBlacklist: ["TR"],
            nodes: [
                ProxyNodeDTO(id: "ru", protocolName: "vless", host: "1.1.1.1", port: 443, countryCode: "RU", pingMs: 20, speedMbps: 90, uploadMbps: 50, e2eVerified: true),
                ProxyNodeDTO(id: "by", protocolName: "vless", host: "1.1.1.2", port: 443, countryCode: "BY", pingMs: 25, speedMbps: 80, uploadMbps: 50, e2eVerified: true),
                ProxyNodeDTO(id: "tr", protocolName: "vless", host: "1.1.1.3", port: 443, countryCode: "TR", pingMs: 30, speedMbps: 70, uploadMbps: 50, e2eVerified: true),
                ProxyNodeDTO(id: "br", protocolName: "vless", host: "2.2.2.1", port: 443, countryCode: "BR", pingMs: 180, speedMbps: 25, uploadMbps: 20, e2eVerified: true),
                ProxyNodeDTO(id: "de", protocolName: "vless", host: "2.2.2.2", port: 443, countryCode: "DE", pingMs: 55, speedMbps: 30, uploadMbps: 25, e2eVerified: true)
            ]
        )
        let eligible = snap.eligibleNodes()
        XCTAssertEqual(eligible.map(\.id), ["br", "de"])
        XCTAssertEqual(NodeSnapshotDTO.youtubeOverlapRank(countryCode: "DE"), 0)
        XCTAssertEqual(NodeSnapshotDTO.youtubeOverlapRank(countryCode: "CZ"), 1)
        XCTAssertEqual(NodeSnapshotDTO.youtubeOverlapRank(countryCode: "CH"), 2)
    }

    func testSnapshotCodableRoundTrip() throws {
        let original = NodeSnapshotDTO(
            version: AppGroupConfig.version,
            generatedAt: "2026-12-28T00:00:00Z",
            youtubeDesync: true,
            extraBlacklist: nil,
            nodes: [
                ProxyNodeDTO(id: "de_1", protocolName: "shadowsocks", host: "198.51.100.1", port: 443, countryCode: "DE", pingMs: 60, speedMbps: 20.5, uploadMbps: 15.0, e2eVerified: true)
            ]
        )
        let encoded = try JSONEncoder().encode(original)
        XCTAssertLessThanOrEqual(encoded.count, AppGroupConfig.maxSnapshotBytes)
        let decoded = try JSONDecoder().decode(NodeSnapshotDTO.self, from: encoded)
        XCTAssertEqual(decoded, original)
    }
}
