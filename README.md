# EwwoNet для iOS (`v2.10.266`) — каркас для macOS / Xcode

Архитектурный проект клиента **EwwoNet iOS** (`com.ewwo.ewwonetios`) с расширением `NetworkExtension` (`PacketTunnelProvider`) и компактным Go-мостом (`go/ioscore`), спроектированным под жёсткий лимит памяти iOS (`~50 МБ` Jetsam для VPN-расширений).

- **Разработчик / издатель:** `UpDate0909` — Telegram: [@UpDate0909](https://t.me/UpDate0909)  
- **Официальный сайт:** https://ewwonet.ewwo.workers.dev/  
- **Поддержать проект:** https://ewwonet.ewwo.workers.dev/donate/  
- **Другие платформы:** [Windows](https://github.com/UpDate0909/EwwoNetWindows) · [Android](https://github.com/UpDate0909/EwwoNetAndroid) · [Android TV](../EwwoNetTV)

## ⚠️ Честный статус сборки и тестирования (Windows)
- **Проверено локально на Windows:** unit-тесты Go-модуля `go/ioscore` (`Blacklist RU/BY/CN/IR/KP`, `Zero-Whitelist`, мягкий приоритет `DE / CZ / LV / LT / EE / IL / AM / GE / KZ` для YouTube, лимит памяти `30 МБ`, бюджет App Group snapshot `<= 128 КБ` / `<= 32` узла, честная ошибка `ErrPacketEngineNotLinked`), валидность XML/plist/entitlements/YAML.
- **НЕ собрано и НЕ протестировано на Windows:** для сборки `EwwoCore.xcframework`, `.xcodeproj`, `.ipa`, запуска симулятора iOS и подписи требуются **macOS + Xcode**.
- **Ограничения Apple для реального iPhone:**
  1. Бесплатный Apple ID (AltStore / Sideloadly) **не выдаёт** entitlement `com.apple.developer.networking.networkextension` (`packet-tunnel-provider`) — для рабочего VPN на iPhone нужен **платный аккаунт Apple Developer (\$99/год)**.
  2. Лимит памяти `PacketTunnelProvider` на iOS — **~50 МБ** (`Jetsam`): сбор/проверка узлов должны оставаться в основном приложении, передавая компактный snapshot в `group.com.ewwo.ewwonetios`.
  3. В текущем каркасе `PacketTunnelProvider` честно возвращает ошибку `501` до линковки `NEPacketTunnelFlow` (`readPackets`/`writePackets`) к полному gVisor/tun2socks-стеку на macOS/Xcode (без фиктивной имитации работы).
  4. В РФ Apple удаляет VPN-приложения из российского App Store.

## Сборка и CI на macOS
1. Готовый workflow [.github/workflows/ios-build.yml](.github/workflows/ios-build.yml) запускает на `macos-latest`: `go test`, `gomobile bind -target=ios`, `xcodegen generate` и `xcodebuild test` (симулятор `iPhone 16`, без подписи).
2. Локально на macOS:
```bash
bash scripts/build_xcframework.sh
xcodegen generate
open EwwoNetIOS.xcodeproj
```
