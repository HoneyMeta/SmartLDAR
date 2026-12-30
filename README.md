<div align="center">

<img src="docs/images/banner-zh.gif" alt="蜂元智能LDAR（SmartLDAR）：开源泄漏检测与修复（LDAR）管理系统" width="100%" />

<h3>面向石化、化工企业和第三方检测机构的开源 LDAR 管理系统</h3>

<p>
  <a href="#为什么现在需要一套好用的-ldar-系统">为什么需要</a> ·
  <a href="#我们在哪些地方做得不一样">特点</a> ·
  <a href="#界面预览">界面预览</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#系统架构">系统架构</a> ·
  <a href="docs/user-manual.md">用户手册</a> ·
  <a href="#开源版与商业版">开源版与商业版</a>
</p>

<p>
  <a href="https://github.com/HoneyMeta/SmartLDAR/stargazers"><img src="https://img.shields.io/github/stars/HoneyMeta/SmartLDAR?style=flat-square&logo=github&color=yellow" alt="Stars" /></a>
  <a href="https://github.com/HoneyMeta/SmartLDAR/releases"><img src="https://img.shields.io/github/v/release/HoneyMeta/SmartLDAR?style=flat-square&color=blue" alt="Release" /></a>
  <a href="https://github.com/HoneyMeta/SmartLDAR/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/HoneyMeta/SmartLDAR/ci.yml?branch=main&style=flat-square&label=CI" alt="CI" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0--or--later-006E78?style=flat-square" alt="License: AGPL-3.0-or-later" /></a>
</p>

<p>
  <a href="README.md"><img src="https://img.shields.io/badge/简体中文-006E78?style=flat-square" alt="简体中文" /></a>
  <a href="README.en.md"><img src="https://img.shields.io/badge/English-d9d9d9?style=flat-square" alt="English" /></a>
</p>

<a href="https://www.honeymeta.com/smartldar/"><img src="https://img.shields.io/badge/%E8%8E%B7%E5%8F%96%E5%95%86%E4%B8%9A%E7%89%88-%E5%9C%B0%E6%96%B9%E6%A0%87%E5%87%86%E5%8C%85%20%C2%B7%20%E6%8A%A5%E4%BB%B7%20%C2%B7%20%E9%A2%84%E7%BA%A6%E6%BC%94%E7%A4%BA-E8912D?style=for-the-badge" alt="获取商业版：地方标准包 · 报价 · 预约演示" /></a>

</div>

**蜂元智能LDAR（SmartLDAR）** 是一套开源的泄漏检测与修复（LDAR）管理系统，面向石化、化工企业和第三方检测机构。从密封点建档、现场检测、维修复测，到合规自查、排放核算和年度报告，在一套系统里完成。

系统装在自己的服务器上，数据留在自己手里。检测人员用手机离线干活，直连检测仪读数；AI 帮着建档、排计划、查法规、起草报告，检测数据只来自人和仪器。

**想先看看？** Windows 电脑下载[免安装体验包](https://github.com/HoneyMeta/SmartLDAR/releases/latest)（文件名带 `trial`），解压后双击就能用，自带数据库和演示数据。

<p align="center">
  <img src="docs/images/architecture-zh.webp" alt="蜂元智能LDAR 系统架构" width="100%" />
</p>

---

## 为什么现在需要一套好用的 LDAR 系统

2027 年 1 月 1 日起，挥发性有机物环境保护税试点施行（财税〔2026〕50 号），密封点达到 2000 个的排污单位，设备与管线组件的密封点也要核算排放量。HJ 1230 修改单（征求意见稿）新增了排放量核算方法：检测数据满足要求的密封点用相关方程法，不满足要求的只能用平均排放系数法。LDAR 数据是否完整、规范、经得起核查，开始直接影响企业申报的排放量。

可很多 LDAR 项目还停在 Excel 和纸质记录上：台账和现场对不上，检测记录事后能改，维修期限靠人记，年报临到截止才赶，检查时说不清每条判定的依据。蜂元智能LDAR 把这条链路串起来：

* **建档不从零开始**：导入 Excel 时，AI 先识别各列对应哪个字段，人复核后再导入；以往年度的检测记录也能按表 B.2 整批带进来，逐条标明来源；上传现场照片，AI 找出需要建档的密封点并标在图上，由人逐个确认（预览版）。
* **检测记录经得起查**：手机端离线执行任务，直连谱育 EXPEC 3100（WiFi）、THB8021（蓝牙）读数，驻留时间不够不能结束检测。每条记录由终端签名，事后不能修改；确有错误只能写明原因作废，原记录保留在台账里。
* **该测的不漏，能少测的算得清**：系统按标准排出每个点的检测周期。GB 31570/31571/31572 允许连续三个周期没有泄漏的点把检测周期延长一倍，排计划时会列出本轮有多少个点可以不测、最迟哪天要测，是否采用由企业决定。
* **维修期限由系统盯着**：判定泄漏后自动开出维修单，按标准算出首次维修和修复期限；复测、延迟修复都有记录，快到期和已超期的会提醒。
* **看得出哪里反复漏**：泄漏分析页回看近 1～5 年的记录，列出各类密封点和各装置的泄漏率、修好之后又泄漏的点，以及每种维修方法修完之后再次泄漏的比例。
* **核算和报告随时能出**：按 HJ 1230 修改单（征求意见稿）第 10 章核算排放量，逐点写明用的方法和原因。附录 B 台账、年度报告、检测报告、维修工单按 Word 模板生成，可以换成本单位的模板。还没建台账的，填各类密封点的数量就能先试算一年的排放量和环保税范围。

## 我们在哪些地方做得不一样？

### 1. 每条判定都写明依据

内置国标参数库：GB 37822、GB 31570/31571/31572（含 2024 年修改单）、GB 37823/37824、GB 39728，以及 HJ 1230 的质控参数。参数以“标准包”的形式管理：可以叠加，同一要求取更严的一方，安装时校验签名，每条要求注明依据条款。

合规自查逐点检查检测频次、记录完整性、检测前仪器检查、驻留时间、检测间隔、照片复用、超期未修等规则，并列出依据。省级地方标准包在商业版里提供；标准包的格式是公开的，也可以自己写。

### 2. 企业和第三方检测机构都能用

一个检测机构可以服务多家委托企业，各企业的数据互相隔离。检测人员只看到派给自己的任务；委托企业用只读账号查看自己的台账、检测和维修进度。报告可以加盖资质章，每次加盖都记入审计日志。企业自己开展 LDAR，同样适用。

### 3. AI 帮着干活，但不碰检测数据

<p align="center">
  <img src="docs/images/ai-zh.gif" alt="AI 助手：在侧栏提问，回答带数据和依据" width="88%" />
</p>

每个页面旁边都有 AI 助手，按提问人的权限查数据、查法规。数字员工（档案员、调度员、质控员、核算员）能起草年报分析和任务分派。外部 AI 客户端可以通过 MCP 接口调用同样的工具：查询类只读，起草类只生成草稿。

红线划得很死：

- AI 不生成、不修改检测值、检测时间、检测人员、仪器编号和校准数据；
- AI 的改动先成为草稿，由人逐条批准后才生效；
- AI 提出的关键字段（例如自动标点找到的密封点）由人逐个确认，没有“一键全部确认”。

模型可以接云端服务，也可以接企业自己部署的开源模型（OpenAI 兼容接口）。不开 AI，其余功能照常使用。

### 4. 能按单位的需求改，改了也能退回

扩展字段、新实体、提醒或拦截规则、自定义报表和助手技能，都写成“变更集”。系统先在回滚的事务里试运行，系统管理员逐项核对、批准后发布；发布后可以回滚，数据不删。扩展碰不到检测值和校准数据，也改不了法定报表和排放核算的口径。商业版另有二开助手，用一句话就能起草变更集。

### 5. 部署简单，数据留在本地

一个 Go 可执行文件加一个 PostgreSQL，网页打包在可执行文件里。可以用 Docker Compose 启动，也可以在 Windows 或 Linux 上直接运行。操作日志用哈希链防篡改，自带备份和恢复。按 10 万密封点、5 年检测记录做过性能验收，17 个主要页面的 P95 都在 1 秒以内（[docs/performance.md](docs/performance.md)）。界面有中文和英文，有浅色和深色主题。

---

## 界面预览

以下动图和截图来自开源版，用的是虚构的演示数据：

| | |
|---|---|
| ![工作台：待办、超期提醒和本周期进度，顶栏切换模块](docs/images/home-zh.gif) | ![点位图：缩放查看，点开密封点](docs/images/marking-zh.gif) |
| **工作台**：待办、超期提醒、本周期检测进度一屏看清，顶栏切换模块 | **点位图**：在图上缩放查看密封点，点开就是台账详情 |
| ![命令面板：Ctrl K 输入密封点编号直接打开](docs/images/command-zh.gif) | ![维修：首次维修、修复期限和复测记录](docs/images/repair-zh.gif) |
| **命令面板**：按 Ctrl K，输入密封点编号、页面名称或要做的事 | **维修**：首次维修、修复期限、复测和延迟修复，全程留痕 |
| ![排放核算：按年度和季度核算，看各装置和排放最大的点](docs/images/emission-zh.gif) | ![AI 助手：侧栏提问，回答带数据和依据](docs/images/ai-zh.gif) |
| **排放核算**：按年度、季度核算，分装置、分类型汇总，逐点可查 | **AI 助手**：直接提问，回答带上系统里的数据和法规出处 |
| ![泄漏分析：各季度和各类密封点的泄漏率，反复泄漏的密封点](docs/images/leaks-zh.webp) | ![排放量试算：填各类密封点的数量，估出一年的排放量和环保税范围](docs/images/estimate-zh.webp) |
| **泄漏分析**：各类密封点和装置的泄漏率，哪些点修好了又漏 | **排放量试算**：没有台账也能算，填数量就出一年的排放量和税额范围 |

**手机端**（Flutter，开源）：离线执行检测任务，直连检测仪读数，跟踪维修。

<p align="center">
  <img src="docs/images/mobile-zh.webp" alt="手机端：离线任务、仪器直连读数、连接检测仪、维修跟踪" width="100%" />
</p>

---

## 快速开始

### 在 Windows 上先体验

不用装数据库，也不用会命令行：

1. 从 [Releases](https://github.com/HoneyMeta/SmartLDAR/releases/latest) 下载 `smartldar-<版本>-windows-amd64-trial.zip`（约 36 MB，64 位 Windows 10 / 11）。
2. 解压整个压缩包，双击“双击开始体验.cmd”。第一次约需 1 分钟，然后自动打开浏览器。
3. 用窗口里显示的账号和密码登录。看完关掉窗口；不要了就删掉文件夹。

程序没有代码签名，Windows 会提示“已保护你的电脑”，点“更多信息”再点“仍要运行”。体验包只在本机运行，演示数据是虚构的，不能当正式系统用。

### Docker Compose

需要 Docker 24+ 和 Docker Compose v2。用发布好的镜像启动，不用下载源码：

```sh
mkdir smartldar && cd smartldar
curl -fLO https://github.com/HoneyMeta/SmartLDAR/releases/latest/download/docker-compose.yml
echo "DB_PASSWORD=$(openssl rand -hex 16)" > .env      # 数据库密码
docker compose up -d
docker compose run --rm -e SMARTLDAR_ADMIN_PASSWORD='换成强密码' app admin create -org "单位名称" -kind agency -user admin
```

打开 `http://服务器:18650`，用 `admin` 和上面设的密码登录。

想先看演示数据，再运行一次（虚构的企业和记录，不要在生产库里运行）：

```sh
docker compose run --rm -e SMARTLDAR_ADMIN_PASSWORD='换成强密码' app seed-demo
```

演示数据带 `demo-detector`（检测员）、`demo-qc`（质控员）、`demo-repair`（维修员）、`demo-manager`（项目经理）、`demo-client`（委托企业，只读）等账号，密码是命令里给的那个。

> 国内访问 GitHub 较慢时，Compose 文件可以从 Gitee 下载：`curl -fLO https://gitee.com/honeymeta/SmartLDAR/raw/main/deploy/quickstart/docker-compose.yml`。镜像拉不动的，在 `.env` 里换成镜像站，写法见这个文件开头的说明。

要改代码、要导出 PDF 年报（镜像里要带 LibreOffice），或者要接 AI，见[部署说明](docs/deploy-guide.md)：从源码构建是 `git clone` 后在 `deploy/` 下运行 `docker compose up -d --build`，首次约 5～10 分钟。源码也有 Gitee 镜像：`git clone https://gitee.com/honeymeta/SmartLDAR.git`

### 发布包和手机端

[Releases](https://github.com/HoneyMeta/SmartLDAR/releases) 里有 Linux（amd64、arm64）和 Windows（amd64）的可执行文件，配好 PostgreSQL 14+ 即可运行；还有开源版的 Android 安装包。手机端登录时填服务器地址（如 `http://192.168.1.10:18650`）和检测员账号。

<details>
<summary><b>展开查看：直接运行、HTTPS、备份恢复与本地开发</b></summary>

#### 直接运行

```sh
export SMARTLDAR_DB_URL='postgres://smartldar:密码@127.0.0.1:5432/smartldar'
export SMARTLDAR_DATA=/var/lib/smartldar
smartldar serve
```

数据库结构在启动时自动升级。Linux 的 systemd 服务文件和 Windows 的启动脚本在 `deploy/linux`、`deploy/windows`。对外服务时放在 HTTPS 反向代理后面，`SMARTLDAR_PUBLIC_URL` 填 `https://` 开头的地址。备份、恢复、升级和 AI 接入见 [docs/deploy-guide.md](docs/deploy-guide.md)。

#### 本地开发

需要 Go 1.26、Node.js 22+、pnpm 10、PostgreSQL 14+；手机端需要 Flutter。开发环境、测试和代码规则见 [CONTRIBUTING.md](CONTRIBUTING.md)。

</details>

---

## 完整功能清单

<details>
<summary><b>展开查看全部功能</b></summary>

| 模块 | 功能 |
|---|---|
| **台账与标点** | • 企业、装置、区域、群组、密封点，带现场照片和点位图；照片按版本保存<br>• Excel 导入：AI 识别列和字段的对应关系，人复核后导入<br>• 历史检测记录按表 B.2 整批导入：先预览，数值和时间照原表，标明来源，可整批撤销<br>• 不可达点、免予检测的点写明原因和依据，按所执行标准的条款判断是否成立<br>• 自动标点（预览版）：AI 在现场照片上找出需要建档的密封点，人逐个确认<br>• 设备类别库；新建装置可以从装置模板带出常见的区域划分（开源版带一个常减压装置示例） |
| **检测** | • 按法规频次生成检测计划和任务，派给检测员<br>• 手机端离线执行，直连 EXPEC 3100（WiFi）、THB8021（蓝牙），另有模拟仪器供培训<br>• 驻留时间、净检测值、稀释倍数、熄火警告；不可达点做目视检查<br>• 终端签名，记录不能修改，只能写明原因作废；自动记录手机时钟偏差 |
| **维修** | • 判定泄漏后自动开维修单，按标准算首次维修和修复期限<br>• 维修尝试、复测、延迟修复申请与审批，超期提醒<br>• 泄漏分析：近 1～5 年各季度、各类密封点、各装置的泄漏率，反复泄漏的点，按期修复率，各种维修方法的效果 |
| **质控** | • 检测前零点和示值误差检查、背景值测定<br>• 校准气体有效期、仪器校准到期提醒<br>• 合规自查：检测频次、记录完整性、驻留时间、检测间隔、照片复用、超期未修等，列出依据 |
| **排放核算与报告** | • 按 HJ 1230 修改单（征求意见稿）第 10 章核算：相关方程法，数据不满足要求的点改用平均排放系数法并说明原因<br>• 按年、按季汇总，分装置、分类型；可以估算环保税额，供与申报数核对<br>• 排放量试算：不用台账，填密封点数量就能估出一年的排放量和税额范围<br>• 附录 B 台账（Excel）、附录 D 年度报告（Word，可转 PDF）<br>• Word 模板引擎：三份通用模板，可上传本单位模板（拒绝宏、嵌入对象和外部链接），可加盖资质章 |
| **AI** | • 侧栏助手、数字员工（档案员、调度员、质控员、核算员）、法规知识库<br>• AI 的改动先成为草稿，人逐条批准；MCP 接口<br>• OpenAI 兼容接口，云端或自部署模型；可设每月用量上限 |
| **平台** | • 多企业数据隔离、角色权限、委托企业只读门户<br>• 标准包：叠加、就严取值、签名校验<br>• 二开变更集：扩展字段、新实体、规则、报表、助手技能；试运行、批准、发布、回滚<br>• 哈希链审计日志、备份与恢复、中英文界面、浅色和深色主题 |

</details>

---

## 系统架构

- `server/`：Go 服务端，单一可执行文件，网页打包在内。`internal/ldar` 是台账、检测、维修和质控，`internal/emission` 是排放核算（带黄金用例测试），`internal/report` 和 `internal/docxtpl` 是报表和 Word 模板，`internal/ai`、`internal/agent`、`internal/kb` 是 AI 助手、数字员工和法规知识库，`internal/ext` 是二开变更集。
- `web/`：Vue 3、Element Plus、ECharts 的单页前端。
- `mobile/`：Flutter 手机端（先做 Android），本地数据库离线工作，联网后上传。
- `deploy/`：Dockerfile、Compose、Linux 和 Windows 的运行样例、发布脚本。
- `eval/`：自动标点评测集的说明、标注和评测脚本。

<details>
<summary><b>展开查看：主要环境变量</b></summary>

| 变量 | 说明 |
|---|---|
| `SMARTLDAR_DB_URL` | PostgreSQL 连接串（必填） |
| `SMARTLDAR_DATA` | 数据目录：照片、附件、外部标准包、报告文件 |
| `SMARTLDAR_ADDR` | 监听地址，默认 `:18650` |
| `SMARTLDAR_PUBLIC_URL` | 经反向代理对外时的地址；`https://` 开头时开启安全 Cookie |
| `SMARTLDAR_AI_BASE_URL` / `_API_KEY` / `_MODEL` / `_VISION_MODEL` | OpenAI 兼容的大模型接口；不填则不启用 AI |
| `SMARTLDAR_AI_MONTHLY_TOKENS` | 每月 AI 用量上限，0 表示不限 |
| `SMARTLDAR_ADMIN_PASSWORD` | `admin create` 和 `seed-demo` 使用的密码 |

完整列表见 [docs/deploy-guide.md](docs/deploy-guide.md)。

</details>

### 文档

| 文档 | 内容 |
|---|---|
| [docs/user-manual.md](docs/user-manual.md) | 用户手册 |
| [docs/deploy-guide.md](docs/deploy-guide.md) | 部署说明：Docker 和直接运行、环境变量、AI 接入、备份恢复升级、HTTPS |
| [docs/guide-customization.md](docs/guide-customization.md) | 二开说明：扩展字段、新实体、规则、自定义报表 |
| [docs/report-auto-marking.md](docs/report-auto-marking.md) | 自动标点评测报告（合成照片） |
| [docs/instruments.md](docs/instruments.md) | 仪器通信协议 |
| [docs/mobile-api.md](docs/mobile-api.md) | 手机端接口 |
| [docs/performance.md](docs/performance.md) | 性能验收：10 万密封点、5 年记录 |
| [docs/editions.md](docs/editions.md) | 开源版与商业版的范围 |
| [CHANGELOG.md](CHANGELOG.md) | 更新记录 |

### 如实说明

- 排放核算依据的 HJ 1230 修改单目前还是征求意见稿，正式发布后按正式稿调整。
- 自动标点是预览版。在 30 张合成照片、405 个密封点上，召回率 71.4%、精确率 72.8%，没有达到验收线；评测标注由大模型完成，没有人工复核。详见[评测报告](docs/report-auto-marking.md)。所以它找到的每个点都要人逐个确认。
- 排放核算、排放量试算和税额估算用来核对数据、发现问题，不是申报依据，也不是“少缴税”的工具。

---

## 开源版与商业版

| 对比项 | 开源版 | 商业版 |
|---|---|---|
| 版本 | 基于 AGPL-3.0 免费使用 | 与开源版版本号相同，同步发布 |
| 合规内核与 AI | 台账、标点、检测、维修、质控、合规自查、排放核算、年报；全部 AI 功能 | 同开源版 |
| 法规参数 | 国家标准参数库；标准包机制，可以自己写包 | 另有上海、江苏、浙江、广东、河南、山东、天津、河北的地方标准包及更新 |
| 监管报送 | — | 广东 2016 数据上报规范表 1～6、长三角 310007 附录 C 导出 |
| 装置与报告模板 | 三份通用报告模板、一个常减压装置示例 | 炼化装置模板包（11 种装置），行业和各省的报告模板包 |
| 二开 | 手写变更集，试运行、批准、发布、回滚 | 另有二开助手：一句话起草变更集并自动试运行 |
| 仪器驱动 | 谱育 EXPEC 3100、THB8021 | 另有赛默飞 TVA2020、LDARtools phx42，以后陆续增加 |
| 手机端 | 源码和开源版安装包 | 商业版安装包（含商业仪器驱动） |
| 授权与服务 | AGPL-3.0；社区支持（GitHub Issue） | 商业授权（可闭源集成、以托管服务提供）；实施、维护、定制服务 |

商业版的代码不在本仓库里。开源版和商业版的数据库结构完全相同，可以互相切换，不用迁移数据。

## 使用方式

- **开源自托管**：按上面的[快速开始](#快速开始)部署，基于 AGPL-3.0 在自己的服务器上运行。
- **商业版与授权**：需要地方标准包、监管报送导出、更多仪器驱动，或者要闭源集成、以托管服务提供而不承担 AGPL 义务，请看 [COMMERCIAL-LICENSE.md](COMMERCIAL-LICENSE.md)、[官网介绍页](https://www.honeymeta.com/smartldar/)，或联系 `dev@honeymeta.com`。没有在线试用环境；想自己看，用 [Windows 体验包](#在-windows-上先体验)，也可以预约演示。

## 路线图与贡献

- **路线图**：用真实现场照片做自动标点验收；HJ 1230 修改单正式发布后更新核算；更多仪器驱动和地方标准包。
- **参与贡献**：提交 Issue、修复、翻译或标准包前，请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 和[行为准则](CODE_OF_CONDUCT.md)；首次提交 PR 需要签署 [CLA](CLA.md)；安全问题请按 [SECURITY.md](SECURITY.md) 私下报告。

## 许可证

Copyright (C) 2026 蜂元科技（郑州）有限责任公司（HoneyMeta Technology (Zhengzhou) Co., Ltd.）

蜂元智能LDAR 采用 **GNU Affero 通用公共许可证 v3.0 或更高版本**（[LICENSE](LICENSE)）。第三方组件见 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。“蜂元”“蜂元智能LDAR”“SmartLDAR”的名称、标志和插画不随 AGPL 授权，见 [NOTICE](NOTICE)。
