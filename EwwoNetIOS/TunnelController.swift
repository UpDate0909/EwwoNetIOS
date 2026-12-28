import Foundation
import NetworkExtension

@MainActor
final class TunnelController: ObservableObject {
    @Published var statusText: String = "Отключён"
    @Published var isConnected: Bool = false
    @Published var lastError: String = ""
    @Published var youtubeDesyncEnabled: Bool = true

    private var manager: NETunnelProviderManager?

    init() {
        Task { await refreshManager() }
    }

    func refreshManager() async {
        do {
            let managers = try await NETunnelProviderManager.loadAllFromPreferences()
            self.manager = managers.first
            updateStatus()
        } catch {
            self.lastError = "Требуется macOS/Xcode и платный entitlement NetworkExtension: \(error.localizedDescription)"
        }
    }

    func toggleTunnel() async {
        lastError = ""
        do {
            let mgr = try await ensureManager()
            if mgr.connection.status == .connected || mgr.connection.status == .connecting {
                mgr.connection.stopVPNTunnel()
            } else {
                try mgr.connection.startVPNTunnel()
            }
            updateStatus()
        } catch {
            lastError = error.localizedDescription
        }
    }

    private func ensureManager() async throws -> NETunnelProviderManager {
        if let existing = manager { return existing }
        let mgr = NETunnelProviderManager()
        let proto = NETunnelProviderProtocol()
        proto.providerBundleIdentifier = AppGroupConfig.tunnelBundleID
        proto.serverAddress = "EwwoNet Auto"
        mgr.protocolConfiguration = proto
        mgr.localizedDescription = "EwwoNet"
        mgr.isEnabled = true
        try await mgr.saveToPreferences()
        try await mgr.loadFromPreferences()
        self.manager = mgr
        return mgr
    }

    private func updateStatus() {
        guard let st = manager?.connection.status else {
            isConnected = false
            statusText = "Не настроен"
            return
        }
        switch st {
        case .connected:
            isConnected = true
            statusText = "Защита активна"
        case .connecting:
            isConnected = true
            statusText = "Подключение..."
        case .reasserting:
            isConnected = true
            statusText = "Восстановление..."
        case .disconnecting:
            isConnected = false
            statusText = "Отключение..."
        default:
            isConnected = false
            statusText = "Отключён"
        }
    }
}
