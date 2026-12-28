# Changelog — EwwoNet для iOS

## [2.10.266] - 2026-12-28
- Создан архитектурный каркас `EwwoNetIOS` (`com.ewwo.ewwonetios`, `version 2.10.266`, build `210266`) для сборки на macOS/Xcode (`project.yml` под XcodeGen).
- Добавлен компактный Go-мост `go/ioscore` с ограничением памяти `30 MiB` (`debug.SetMemoryLimit` + `SetGCPercent(25)`) под жёсткий лимит iOS `PacketTunnelProvider` (`~50 МБ` Jetsam), App Group-бюджетом `128 KiB / 32 узла`, чёрным списком `RU, BY, CN, IR, KP`, принципом Zero-Whitelist и мягким приоритетом `DE, CZ, LV, LT, EE, IL, AM, GE, KZ` для YouTube.
- Добавлены `SwiftUI`-интерфейс (`EwwoNetIOS`), расширение `EwwoNetTunnelExtension` (`PacketTunnelProvider`, честно возвращающее `501` до линковки `NEPacketTunnelFlow` на macOS), общие модели `Shared/`, unit-тесты `EwwoNetIOSTests` и `go/ioscore/ioscore_test.go`.
- Добавлены `scripts/build_xcframework.sh` и workflow `.github/workflows/ios-build.yml` (`macos-latest`).
