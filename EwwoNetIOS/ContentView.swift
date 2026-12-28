import SwiftUI

struct ContentView: View {
    @StateObject private var controller = TunnelController()

    private let bg = Color(red: 8/255, green: 13/255, blue: 22/255)
    private let card = Color(red: 17/255, green: 26/255, blue: 41/255)
    private let emerald = Color(red: 16/255, green: 185/255, blue: 129/255)
    private let red = Color(red: 239/255, green: 68/255, blue: 68/255)

    var body: some View {
        ScrollView {
            VStack(spacing: 18) {
                HStack {
                    VStack(alignment: .leading, spacing: 4) {
                        Text("EwwoNet iOS")
                            .font(.title2.bold())
                            .foregroundColor(.white)
                        Text("Автономный ускоритель и защита")
                            .font(.caption)
                            .foregroundColor(.gray)
                    }
                    Spacer()
                    Text("v\(AppGroupConfig.version)")
                        .font(.caption.bold())
                        .padding(.horizontal, 10)
                        .padding(.vertical, 5)
                        .background(card)
                        .foregroundColor(.cyan)
                        .clipShape(Capsule())
                }

                Button {
                    Task { await controller.toggleTunnel() }
                } label: {
                    Text(controller.isConnected ? "Отключить защиту" : "Включить защиту")
                        .font(.headline)
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 16)
                        .background(controller.isConnected ? red : emerald)
                        .foregroundColor(controller.isConnected ? .white : bg)
                        .clipShape(RoundedRectangle(cornerRadius: 16))
                }

                VStack(alignment: .leading, spacing: 10) {
                    Text("Статус: \(controller.statusText)")
                        .font(.subheadline.bold())
                        .foregroundColor(.white)
                    Text("Лимит памяти туннеля (Jetsam): \(AppGroupConfig.memoryBudgetMB) МБ / 50 МБ")
                        .font(.caption)
                        .foregroundColor(.gray)
                    Toggle("YouTube Desync (удержание до cooldown)", isOn: $controller.youtubeDesyncEnabled)
                        .font(.subheadline)
                        .tint(emerald)
                }
                .padding()
                .background(card)
                .clipShape(RoundedRectangle(cornerRadius: 16))

                if !controller.lastError.isEmpty {
                    Text(controller.lastError)
                        .font(.caption)
                        .foregroundColor(.orange)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .padding()
                        .background(card)
                        .clipShape(RoundedRectangle(cornerRadius: 12))
                }

                VStack(alignment: .leading, spacing: 8) {
                    Text("Статус сборки iOS")
                        .font(.caption.bold())
                        .foregroundColor(.orange)
                    Text("Каркас подготовлен для сборки в Xcode на macOS. Для реального VPN-туннеля на iPhone требуется платный аккаунт Apple Developer ($99/год) с entitlement Packet Tunnel Provider и интеграция NEPacketTunnelFlow с EwwoCore.xcframework.")
                        .font(.caption2)
                        .foregroundColor(.gray)
                }
                .padding()
                .background(card)
                .clipShape(RoundedRectangle(cornerRadius: 16))

                VStack(spacing: 8) {
                    Link("Официальный сайт EwwoNet", destination: URL(string: "https://ewwonet.ewwo.workers.dev/")!)
                    Link("Telegram разработчика: @UpDate0909", destination: URL(string: "https://t.me/UpDate0909")!)
                    Link("Поблагодарить / на кофе", destination: URL(string: "https://ewwonet.ewwo.workers.dev/donate/")!)
                }
                .font(.footnote)
                .foregroundColor(.cyan)
                .padding(.top, 8)
            }
            .padding(20)
        }
        .background(bg.ignoresSafeArea())
    }
}
