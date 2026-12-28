import Foundation

enum AppGroupConfig {
    static let suiteName = "group.com.ewwo.ewwonetios"
    static let snapshotFileName = "nodes_snapshot.json"
    static let tunnelBundleID = "com.ewwo.ewwonetios.tunnel"
    static let version = "2.10.266"
    static let maxSnapshotBytes = 128 * 1024
    static let memoryBudgetMB = 30
    static let blacklistedCountries: Set<String> = ["RU", "BY", "CN", "IR", "KP"]
    static let priorityCountries: [String] = ["DE", "NL", "FR", "SE", "US", "GB", "AT", "PL", "JP", "FI"]
}

struct ProxyNodeDTO: Codable, Equatable, Identifiable {
    let id: String
    let protocolName: String
    let host: String
    let port: Int
    let countryCode: String
    let pingMs: Int
    let speedMbps: Double
    let uploadMbps: Double
    let e2eVerified: Bool

    enum CodingKeys: String, CodingKey {
        case id
        case protocolName = "protocol"
        case host
        case port
        case countryCode = "country_code"
        case pingMs = "ping_ms"
        case speedMbps = "speed_mbps"
        case uploadMbps = "upload_mbps"
        case e2eVerified = "e2e_verified"
    }
}

struct NodeSnapshotDTO: Codable, Equatable {
    let version: String
    let generatedAt: String
    let youtubeDesync: Bool
    let extraBlacklist: [String]?
    let nodes: [ProxyNodeDTO]

    enum CodingKeys: String, CodingKey {
        case version
        case generatedAt = "generated_at"
        case youtubeDesync = "youtube_desync"
        case extraBlacklist = "extra_blacklist"
        case nodes
    }

    static func youtubeOverlapRank(countryCode: String) -> Int {
        switch countryCode.trimmingCharacters(in: .whitespacesAndNewlines).uppercased() {
        case "DE":
            return 0
        case "CZ", "LV", "LT", "EE", "IL", "AM", "GE", "KZ":
            return 1
        default:
            return 2
        }
    }

    func eligibleNodes() -> [ProxyNodeDTO] {
        let extra = Set((extraBlacklist ?? []).map { $0.uppercased() })
        return nodes.filter { node in
            let cc = node.countryCode.trimmingCharacters(in: .whitespacesAndNewlines).uppercased()
            return !node.host.isEmpty &&
                node.port > 0 && node.port <= 65535 &&
                !cc.isEmpty &&
                !AppGroupConfig.blacklistedCountries.contains(cc) &&
                !extra.contains(cc)
        }
    }
}
