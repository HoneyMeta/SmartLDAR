# 移动端接口约定

移动端（`mobile/`，Flutter）只通过下面这些接口和服务端交换数据。服务端是唯一判定方：泄漏判定、修复时限、质控结论都以服务端返回为准，手机上显示的阈值只作提示。

## 1. 认证

- `POST /api/auth/login`，请求 `{"username","password","kind":"mobile","device_id"}`，返回 `{"user":{...},"token":"..."}`。
- 之后每个请求带 `Authorization: Bearer <token>`。Bearer 客户端不需要 `X-SmartLDAR` 头。
- `GET /api/auth/me` 取当前用户、权限（`perms`）和可见企业。
- 401 表示令牌失效：清掉令牌，回登录页；本地待上传的数据保留，不清。
- 错误体统一为 `{"error":{"code":"<代码>","message":"<中文说明>","field":"<字段，可无>"}}`；业务规则错误是 400，越权 403，不存在 404。

## 2. 设备登记与签名

- 首次登录后在本机生成 Ed25519 密钥对，私钥只存在系统安全存储（Android Keystore 或 flutter_secure_storage）。
- `POST /api/devices`，请求 `{"id":"<设备 UUID>","name":"<型号>","public_key":"<32 字节公钥的标准 base64>"}`。
  - 同一 id、同一公钥重复登记返回 200；同一 id 换了公钥或属于别的用户返回 400，错误代码 `device_conflict`。
  - 管理员可以吊销设备；吊销后这台设备的签名记录一律拒收（`device_revoked`）。其他拒收代码：`device_unknown`（未登记）、`device_user`（不是本人的设备）、`bad_signature`。
- 签名对象就是要上传的 JSON 原文：手机把一条记录序列化成 JSON 字符串 `s`，对 `s` 的 UTF-8 字节签名，上传 `{"signed": s, "device_id": "...", "device_sig": "<64 字节签名的标准 base64>"}`。
  - 服务端先验签，再把 `s` 解析成记录本身。外层除 `signed`、`device_id`、`device_sig` 以外的字段一律忽略。
  - 这样不需要两端约定规范化格式，也不存在浮点数格式不一致的问题。
- 验签通过的记录标注 `device_verified=true`；没有签名的记录照收，但报告里按"未签名"统计。

## 3. 离线任务包

- `GET /api/my/tasks`：分配给我（或未指定人员）的未完成检测任务。
- `GET /api/my/tasks/{id}/bundle`：一个任务离线所需的全部数据：

```json
{
  "server_time": "2026-12-21T09:00:00+08:00",
  "task": { "id": "...", "name": "...", "kind": "periodic", "due_on": "2026-12-31", "enterprise_id": "...", "unit": "101001 常减压蒸馏装置" },
  "points": [
    { "point_id": "...", "seq": 1, "code": "101001-01-01-0001-001LF", "component": "flange", "medium": "light_liquid",
      "accessible": true, "group_id": "...", "group_code": "101001-01-01-0001", "tag_no": "101-01-001",
      "size_mm": 50, "material": "石脑油", "photo_id": "...", "x": 0.41, "y": 0.52,
      "threshold": 2000, "threshold_ref": "GB 31570—2015 5.3.4",
      "last": { "id": "...", "sv": 7.36, "is_leak": false, "started_at": "...", "detector": "..." } }
  ],
  "groups": [ { "id": "...", "code": "...", "tag_no": "...", "location": "E-101 西 2 m", "photo": { "id": "...", "sha256": "...", "width": 1536, "height": 1024 } } ],
  "instruments": [ { "id": "...", "model": "EXPEC 3100", "serial": "...", "detector_type": "FID", "driver": "expec3100", "calibration_due": "2027-06-30" } ],
  "response_factors": [ { "instrument_model": "EXPEC 3100", "material": "甲苯", "factor": 1.2 } ],
  "qc": { "min_dwell_seconds": 4, "min_gap_seconds": 2 }
}
```

- 照片：`GET /api/files/{sha256}` 原图，`GET /api/files/{sha256}/thumb?max=1600` 缩略图，`GET /api/photos/{photo_id}/marked.jpg?max=1600` 标点图。按 sha256 缓存，内容不会变。
- 检测顺序按 `seq`（编号与路线顺序），不按建档时间。

## 4. 上传

所有上传都幂等：主键由手机生成（UUID），重复上传返回 `duplicate`，按成功处理。上传队列按"先文件、后记录"的顺序执行，网络失败指数退避重试；`rejected` 是数据本身的问题，不重试，在"待处理"里提示用户。

### 4.1 文件

- `POST /api/files`，multipart 字段 `file`，返回 `{"sha256","size","name"}`。同一内容重复上传得到同一个 sha256。
- 只允许 App 内拍照；照片的拍摄时间、设备、sha256 写在引用它的记录里（检测记录的 `photo_sha256`，群组照片的 `taken_at`/`device_id`）。

### 4.2 检测记录

- `POST /api/detections`，请求 `{"items":[...]}`，每批不超过 200 条。每条可以是明文字段，也可以是第 2 节的签名形式。
- 字段：

| 字段 | 说明 |
|---|---|
| `id` | 手机生成的 UUID |
| `point_id`、`task_id` | 任务包里的值；复测另带 `repair_id` |
| `kind` | `periodic`、`initial`、`nonroutine`、`retest`、`visual` |
| `method` | `instrument`、`visual`、`ogi` |
| `started_at`、`ended_at` | RFC 3339，带时区，精确到秒；直连仪器时优先取仪器时间 |
| `instrument_id` | 任务包 `instruments[].id` |
| `reading` | 仪器示值（μmol/mol），停留期间最大值；熄火时 `flameout=true` |
| `background` | 环境本底值 |
| `response_factor` | 可空，服务端按仪器型号和物料补 |
| `dilution` | 稀释倍数，默认 1 |
| `visual_leak` | 目视检测结果，仪器检测时不填 |
| `source_level` | `direct`（蓝牙/WiFi 直连原始读数）、`file`（仪器数据文件）、`manual`（手工录入） |
| `raw` | 直连时的原始读数序列 `[{"t":"...","v":12.3}]`，原样保存 |
| `lat`、`lon` | 定位，可空 |
| `photo_sha256` | 取证照片，可空；须先上传文件 |
| `device_id`、`device_time` | 设备 id 与签名/发送时的手机时间；服务端用它与收到时的服务器时间相减，记录的是手机时钟的偏差 |
| `note` | 备注 |

- 返回 `{"results":[{"id","status":"created|duplicate|rejected","code","error","sv","is_leak","threshold","rule_ref","repair_id","warnings":[]}]}`。`rejected` 时 `code` 给出原因代码（如 `device_unknown`、`device_revoked`、`device_user`、`bad_signature`、`not_found`、`forbidden`），`error` 是中文说明；按 `code` 判断，不要按文字。`is_leak=true` 时服务端已开出维修单，`repair_id` 是它的 id。
- 检测记录只追加。手机上不能改已上传的记录；录错了在网页上作废后重录。

### 4.3 维修与复测

- 待修列表：`GET /api/e/repair?f.status=open&size=200`（另有 `attempted`、`delayed`）。
- 详情：`GET /api/repairs/{id}`。
- 维修记录：`POST /api/repairs/{id}/actions`，请求 `{"id":"<UUID>","at","method","substantive","done_by","note"}`；`id` 用于幂等。
- 复测：按 4.2 上传 `kind=retest`、带 `repair_id` 的检测记录。复测合格由服务端关闭维修单。

### 4.4 仪器检查与本底

- `POST /api/qc/checks`：`{"id","instrument_id","enterprise_id","kind":"prep|zero_span|drift","checked_at","gas_id","response_times":[],"zero":0,"spans":[{"standard":500,"reading":498}],"drift":{...},"ldc":2000,"signature":""}`。（`standard` 是标气标准值，μmol/mol；早期草稿里的 `gas_ppm` 也接受。）
- `POST /api/qc/background`：`{"id","enterprise_id","unit_id","instrument_id","measured_at","values":[...5 个以上]}`。
- 两者 `id` 都用于幂等。

### 4.5 建档拍照与标点

- 需要 `ledger.write` 权限；没有权限的账号在手机上只能看。
- 新照片：先 `POST /api/files`，再 `POST /api/groups/{id}/photos`，请求 `{"id","sha256","kind":"overview|detail","taken_at","device_id","scope_note"}`。`id` 由手机生成（UUID），重发同一个 `id` 返回原照片并带 `"duplicate":true`，不会多出一个版本。
- 标点：`POST /api/groups/{id}/marking`，与网页标点编辑器同一接口；坐标是相对原图的比例（0～1）。只移动点时不要带 `label_x`/`label_y`，标签位置保持不变；带上 `null` 表示改为自动排布。

## 5. 时间

- 服务端时间以 `server_time` 为准；手机记录 `device_time`，服务端据此算时差并存档，时差超过 5 分钟时在记录上给出警告。
- 修复时限、检测周期、泄漏判定一律由服务端计算，手机不自己算。
