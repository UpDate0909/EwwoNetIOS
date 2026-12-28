import Foundation

enum AppGroupStoreError: Error {
    case containerUnavailable
    case snapshotTooLarge(Int)
}

enum AppGroupStore {
    static func snapshotURL() throws -> URL {
        guard let dir = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: AppGroupConfig.suiteName) else {
            throw AppGroupStoreError.containerUnavailable
        }
        return dir.appendingPathComponent(AppGroupConfig.snapshotFileName)
    }

    static func saveSnapshot(_ snapshot: NodeSnapshotDTO) throws {
        let data = try JSONEncoder().encode(snapshot)
        guard data.count <= AppGroupConfig.maxSnapshotBytes else {
            throw AppGroupStoreError.snapshotTooLarge(data.count)
        }
        let url = try snapshotURL()
        try data.write(to: url, options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])
    }

    static func loadSnapshot() throws -> NodeSnapshotDTO {
        let url = try snapshotURL()
        let data = try Data(contentsOf: url)
        guard data.count <= AppGroupConfig.maxSnapshotBytes else {
            throw AppGroupStoreError.snapshotTooLarge(data.count)
        }
        return try JSONDecoder().decode(NodeSnapshotDTO.self, from: data)
    }
}
