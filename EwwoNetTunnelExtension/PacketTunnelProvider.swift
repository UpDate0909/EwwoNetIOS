import NetworkExtension
import os.log

/// NEPacketTunnelProvider runs inside a strict ~50 MB Jetsam memory envelope on iOS.
/// Node harvesting and heavy probing stay in the host SwiftUI app and pass a compact
/// <=128 KiB snapshot via App Group (`group.com.ewwo.ewwonetios`).
///
/// NOTE: Linking `EwwoCore.xcframework` (`gomobile bind -target=ios`) and wiring
/// `packetFlow.readPackets` / `writePackets` to the gVisor/tun2socks engine must be
/// completed and signed on macOS with a paid Apple Developer NetworkExtension entitlement.
final class PacketTunnelProvider: NEPacketTunnelProvider {
    private let logger = Logger(subsystem: "com.ewwo.ewwonetios.tunnel", category: "tunnel")

    override func startTunnel(options: [String: NSObject]?, completionHandler: @escaping (Error?) -> Void) {
        logger.info("EwwoNet iOS PacketTunnelProvider starting (v\(AppGroupConfig.version, privacy: .public))")

        let settings = NEPacketTunnelNetworkSettings(tunnelRemoteAddress: "198.18.0.1")
        settings.mtu = 1400
        let ipv4 = NEIPv4Settings(addresses: ["198.18.0.2"], subnetMasks: ["255.255.255.0"])
        ipv4.includedRoutes = [NEIPv4Route.default()]
        settings.ipv4Settings = ipv4
        let ipv6 = NEIPv6Settings(addresses: ["fdfe:ed10:9090::2"], networkPrefixLengths: [64])
        ipv6.includedRoutes = [NEIPv6Route.default()]
        settings.ipv6Settings = ipv6
        settings.dnsSettings = NEDNSSettings(servers: ["198.18.0.1"])

        setTunnelNetworkSettings(settings) { [weak self] err in
            if let err = err {
                self?.logger.error("Failed to apply tunnel network settings: \(err.localizedDescription, privacy: .public)")
                completionHandler(err)
                return
            }
            // Fail honestly instead of silently claiming traffic is protected before EwwoCore.xcframework is linked on macOS.
            let unlinkedErr = NSError(
                domain: "com.ewwo.ewwonetios.tunnel",
                code: 501,
                userInfo: [NSLocalizedDescriptionKey: "EwwoCore.xcframework packet engine is not linked yet. Build and wire NEPacketTunnelFlow on macOS/Xcode."]
            )
            completionHandler(unlinkedErr)
        }
    }

    override func stopTunnel(with reason: NEProviderStopReason, completionHandler: @escaping () -> Void) {
        logger.info("EwwoNet iOS PacketTunnelProvider stopped (reason=\(reason.rawValue))")
        completionHandler()
    }
}
