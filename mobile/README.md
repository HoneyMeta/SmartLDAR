# 蜂元智能LDAR 移动端

现场终端（Flutter，先做 Android）：检测任务离线执行、仪器直连读数、维修与复测、质控记录、群组拍照与点位确认。接口约定见 `../docs/mobile-api.md`，仪器通信协议见 `../docs/instruments.md`（商业版另有 TVA2020、phx42 驱动）。入口：开源版 `lib/main.dart`，商业版 `lib/main_pro.dart`。许可证 AGPL-3.0-or-later。

## 构建

```sh
flutter pub get
dart run build_runner build --force-jit   # 改了 lib/data/db.dart 之后（drift 代码生成）
flutter gen-l10n                          # 改了 lib/l10n/*.arb 之后（构建时也会自动生成）
flutter analyze
flutter test
flutter build apk --debug
```

- `build_runner` 需要 `--force-jit`：sqlite3 3.x 带 build hooks，AOT 编译构建脚本会失败。
- 生成的 `lib/data/db.g.dart` 和 `lib/l10n/gen/` 已提交，单纯构建不必重新生成。
- 数据库结构记录在 `drift_schemas/schema_v1.sql`，`test/data/db_schema_test.dart` 比对。改表要提升 `schemaVersion`、写升级步骤，再用 `SMARTLDAR_WRITE_SCHEMA=1 flutter test test/data/db_schema_test.dart` 记录新版本结构。
- 正式包签名：在仓库外放一个属性文件（`storeFile`、`storePassword`、`keyAlias`、`keyPassword`），用环境变量 `SMARTLDAR_ANDROID_SIGNING` 指向它，或放在 `android/key.properties`（已忽略），再 `flutter build apk --release`。没有这个文件时，release 包用调试密钥签名，只能用于测试。
- 连开发服务器的只读集成测试：设置 `SMARTLDAR_DEV_URL` 和 `SMARTLDAR_ADMIN_PASSWORD` 后运行 `flutter test test/integration`（默认跳过）。

## 目录

| 路径 | 内容 |
|---|---|
| `lib/core/` | HTTP 客户端与错误、设备密钥（Ed25519）与签名、安全存储、时间格式、Android 平台钩子 |
| `lib/data/` | drift 本地库（任务、点位、群组、仪器、本机检测记录、上传队列）与任务包解析 |
| `lib/sync/` | 上传队列、任务包下载、照片缓存、记录写入 |
| `lib/instruments/` | 仪器驱动接口、EXPEC 3100（WiFi/TCP）、THB8021（BLE）、TVA2020 与 phx42（经典蓝牙 SPP，`link.dart` 为通用串口链路）、模拟仪器、驻留取最大值 |
| `lib/ui/` | 页面：登录、任务/点位/检测、维修、质控、上传、群组照片与点位确认、设置 |
| `android/app/src/main/kotlin/.../MainActivity.kt` | 绑定仪器 WiFi、网络恢复事件、设备型号、经典蓝牙 SPP 通道（`smartldar/spp`） |

## 依赖与许可证

只用 MIT、BSD、Apache-2.0 许可的包；新增依赖前先核对其许可证（含传递依赖）。

| 包 | 许可证 |
|---|---|
| drift, drift_flutter, drift_dev, uuid, permission_handler, geolocator | MIT |
| http, path, path_provider, intl, crypto, camera, flutter_secure_storage, flutter_reactive_ble, build_runner, flutter_lints | BSD-3-Clause |
| cryptography | Apache-2.0 |

蓝牙用 flutter_reactive_ble（BSD-3-Clause）；flutter_blue_plus 用的是自定义许可证（pub.dev 识别不出标准许可证），不用。网络状态和设备型号由 `MainActivity.kt` 提供，没有引入 connectivity_plus / device_info_plus（它们在 Linux 平台的传递依赖是 MPL-2.0）。
