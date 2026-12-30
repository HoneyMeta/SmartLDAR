<div align="center">

<img src="docs/images/banner-en.gif" alt="SmartLDAR (蜂元智能LDAR): open-source leak detection and repair software" width="100%" />

<h3>Open-source LDAR software for petrochemical and chemical plants and the testing agencies that serve them</h3>

<p>
  <a href="#why-now">Why now</a> ·
  <a href="#what-we-do-differently">What is different</a> ·
  <a href="#screenshots">Screenshots</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="docs/user-manual.md">User manual (Chinese)</a> ·
  <a href="#open-source-and-commercial-editions">Editions</a>
</p>

<p>
  <a href="https://github.com/HoneyMeta/SmartLDAR/stargazers"><img src="https://img.shields.io/github/stars/HoneyMeta/SmartLDAR?style=flat-square&logo=github&color=yellow" alt="Stars" /></a>
  <a href="https://github.com/HoneyMeta/SmartLDAR/releases"><img src="https://img.shields.io/github/v/release/HoneyMeta/SmartLDAR?style=flat-square&color=blue" alt="Release" /></a>
  <a href="https://github.com/HoneyMeta/SmartLDAR/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/HoneyMeta/SmartLDAR/ci.yml?branch=main&style=flat-square&label=CI" alt="CI" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0--or--later-006E78?style=flat-square" alt="License: AGPL-3.0-or-later" /></a>
</p>

<p>
  <a href="README.md"><img src="https://img.shields.io/badge/简体中文-d9d9d9?style=flat-square" alt="简体中文" /></a>
  <a href="README.en.md"><img src="https://img.shields.io/badge/English-006E78?style=flat-square" alt="English" /></a>
</p>

<a href="https://www.honeymeta.com/smartldar/"><img src="https://img.shields.io/badge/Commercial%20edition-provincial%20packs%20%C2%B7%20pricing%20%C2%B7%20book%20a%20demo-E8912D?style=for-the-badge" alt="Commercial edition: provincial packs · pricing · book a demo" /></a>

</div>

**SmartLDAR (蜂元智能LDAR)** is open-source leak detection and repair (LDAR) software for petrochemical and chemical plants and for the third-party testing agencies that serve them. It covers the whole chain in one system: registering components, field surveys, repairs and re-tests, compliance self-checks, emission accounting and the annual report.

You run it on your own server and keep your data. Technicians work offline on a phone that reads the gas analyser directly. AI helps register components, plan work, look up regulations and draft reports, but readings come only from people and instruments. SmartLDAR follows Chinese regulations; the interface is available in Chinese and English.

**Want a quick look?** On a Windows PC, download the [no-install trial](https://github.com/HoneyMeta/SmartLDAR/releases/latest) (the file with `trial` in its name), unzip it and double-click: database and demo data included.

<p align="center">
  <img src="docs/images/architecture-en.webp" alt="SmartLDAR architecture" width="100%" />
</p>

---

## Why now

From 1 January 2027, China's pilot environmental protection tax on volatile organic compounds applies (Cai Shui [2026] No. 50). Facilities with 2,000 or more components must account for the emissions from equipment and piping components. The draft amendment to HJ 1230 adds the accounting method: components with valid survey data use the correlation equations; components without valid data must use the average emission factors. Whether LDAR data is complete, consistent and auditable now directly affects the emissions a facility reports.

Many LDAR programmes still run on spreadsheets and paper: the inventory does not match the plant, survey records can be edited afterwards, repair deadlines live in someone's head, the annual report is rushed at the deadline, and nobody can show which rule each decision followed. SmartLDAR ties the chain together:

* **Registering components without starting from scratch**: when you import a spreadsheet, AI proposes which column maps to which field and a person reviews it; upload a site photo and AI marks the components that must be registered, for a person to confirm one by one (preview).
* **Survey records that stand up to audits**: the mobile app runs surveys offline and reads EXPEC 3100 (Wi-Fi) and THB8021 (Bluetooth) analysers directly; a survey cannot end before the minimum dwell time. Each record is signed on the device and cannot be edited; a wrong record can only be voided with a reason, and the original stays in the ledger.
* **Repair deadlines tracked by the system**: a leak opens a repair order with the first-attempt and final repair deadlines of the applicable standard; re-tests and delayed repairs are recorded, and orders that are due soon or overdue are flagged.
* **See what keeps leaking**: leak analysis looks back over one to five years: leak rates by component type and process unit, components that leaked again after a repair, and how often each repair method failed to hold.
* **Accounting and reports on demand**: emissions are calculated per chapter 10 of the draft HJ 1230 amendment, with the method and the reason recorded for every component. Ledgers, the annual report, survey reports and repair orders come from Word templates, which you can replace with your own. No inventory yet? Enter how many components of each type you have for a first estimate of a year's emissions and the range of the tax.

## What we do differently

### 1. Every decision shows its rule

National standards are built in: GB 37822, GB 31570/31571/31572 (with the 2024 amendments), GB 37823/37824, GB 39728 and the HJ 1230 quality-control parameters. Parameters live in standard packs: packs can be layered, the stricter requirement wins, signatures are checked on installation, and every requirement cites its clause.

The compliance self-check tests every component against the rules for survey frequency, complete records, pre-survey instrument checks, dwell time, survey intervals, reused photos and overdue repairs, and cites the rule for each finding. Provincial packs come with the commercial edition; the pack format is open, so you can also write your own.

### 2. Built for plants and for testing agencies

One testing agency can serve many client plants, with each plant's data kept apart. Technicians see only the tasks assigned to them; client plants get read-only accounts to follow their inventory, surveys and repairs. Reports can carry the agency's certification seal, and every use of the seal is audited. Plants that run LDAR themselves use the same system.

### 3. AI does the legwork but never touches readings

<p align="center">
  <img src="docs/images/ai-en.gif" alt="AI assistant: ask in the side panel and get answers with data and sources" width="88%" />
</p>

An AI assistant sits beside every page and looks up data and regulations within the user's permissions. Digital employees (archivist, dispatcher, QC officer, accountant) draft annual-report analysis and task assignments. External AI clients can call the same tools over MCP: query tools are read-only, drafting tools only create drafts.

The lines are fixed:

- AI never creates or edits readings, survey times, technicians, instrument IDs or calibration data;
- every AI change starts as a draft and takes effect only after a person approves it, one by one;
- key fields proposed by AI (such as components found by auto-marking) are confirmed one at a time; there is no "confirm all".

Connect a cloud model or one you host yourself (any OpenAI-compatible API). With AI switched off, everything else still works.

### 4. Adapt it to your organisation, and undo it

Custom fields, new entities, reminder or blocking rules, custom reports and assistant skills are written as change sets. A change set first runs as a dry run in a rolled-back transaction; an administrator reviews it item by item and approves it before it is published, and it can be rolled back without deleting data. Extensions cannot touch readings or calibration data, or change statutory reports and the emission accounting method. The commercial edition adds an assistant that drafts change sets from one sentence.

### 5. Simple to run, data stays on site

One Go binary and a PostgreSQL database; the web app is built into the binary. Run it with Docker Compose, or directly on Windows or Linux. The audit log is hash-chained, and backup and restore are built in. Performance was tested with 100,000 components and five years of surveys: the 95th percentile of all 17 main pages stays under one second ([docs/performance.md](docs/performance.md)). Light and dark themes.

---

## Screenshots

The animations and screenshots below come from the open-source edition with fictional demo data. The demo data itself is in Chinese.

| | |
|---|---|
| ![Workbench: to-dos, overdue items and survey progress; switch modules from the top bar](docs/images/home-en.gif) | ![Drawing: zoom in and open a component](docs/images/marking-en.gif) |
| **Workbench**: to-dos, overdue items and this period's progress on one screen; switch modules from the top bar | **Drawings**: zoom in on the component drawing and open a component's record |
| ![Command palette: Ctrl K, type a component code to open it](docs/images/command-en.gif) | ![Repairs: first attempt, deadline and re-test records](docs/images/repair-en.gif) |
| **Command palette**: press Ctrl K and type a component code, a page or what you want to do | **Repairs**: first attempt, deadlines, re-tests and delayed repairs, all on record |
| ![Emission accounting by year and quarter, by unit and by component](docs/images/emission-en.gif) | ![AI assistant: answers with data and sources](docs/images/ai-en.gif) |
| **Emission accounting**: by year and quarter, by unit and component type, down to each component | **AI assistant**: ask a question and get an answer with the data and the regulation it relies on |
| ![Leak analysis: leak rates by quarter and component type, points that keep leaking](docs/images/leaks-en.webp) | ![Emission estimate: enter component counts, get a year's emissions and the range of the tax](docs/images/estimate-en.webp) |
| **Leak analysis**: leak rates by component type and unit, and what leaked again after a repair | **Emission estimate**: no inventory needed; enter the counts for a year's emissions and the range of the tax |

**Mobile app** (Flutter, open source): offline surveys, direct instrument readings, repair follow-up.

<p align="center">
  <img src="docs/images/mobile-en.webp" alt="Mobile app: offline tasks, live readings, instrument links, repair follow-up" width="100%" />
</p>

---

## Quick start

### Try it on Windows

No database to install, no command line:

1. From [Releases](https://github.com/HoneyMeta/SmartLDAR/releases/latest) download `smartldar-<version>-windows-amd64-trial.zip` (about 36 MB, 64-bit Windows 10 or 11).
2. Extract the whole zip file and double-click the `.cmd` file in it. The first start takes about a minute, then the browser opens.
3. Sign in with the account and password shown in the window; **EN** in the top bar switches to English. Close the window when you are done, delete the folder to remove everything.

The program is not code-signed, so Windows may say it protected your PC: choose "More info", then "Run anyway". The trial runs on your computer only, its data is fictional, and it is not meant for production.

### Docker Compose

Requires Docker 24+ and Docker Compose v2. This uses the published image (amd64, arm64); there is no source to download or build:

```sh
mkdir smartldar && cd smartldar
curl -fLO https://github.com/HoneyMeta/SmartLDAR/releases/latest/download/docker-compose.yml
echo "DB_PASSWORD=$(openssl rand -hex 16)" > .env      # database password
docker compose up -d
docker compose run --rm -e SMARTLDAR_ADMIN_PASSWORD='use-a-strong-password' app admin create -org "Your organisation" -kind agency -user admin
```

Open `http://your-server:18650` and sign in as `admin` with that password.

To try it with demo data, also run (fictional plants and records; never run it on a production database):

```sh
docker compose run --rm -e SMARTLDAR_ADMIN_PASSWORD='use-a-strong-password' app seed-demo
```

The demo data includes the accounts `demo-detector` (technician), `demo-qc` (QC officer), `demo-repair` (repairer), `demo-manager` (project manager) and `demo-client` (client plant, read-only), all with the password given in the command.

To change the code, or to export annual reports as PDF (which needs LibreOffice in the image), build from source: `git clone https://github.com/HoneyMeta/SmartLDAR.git`, then in `deploy/` copy `.env.example` to `.env`, set `DB_PASSWORD` and run `docker compose up -d --build`. The first build takes 5 to 10 minutes.

### Release archives and the mobile app

[Releases](https://github.com/HoneyMeta/SmartLDAR/releases) has binaries for Linux (amd64, arm64) and Windows (amd64), which need PostgreSQL 14 or later, and the open-source Android app. In the app, enter the server address (for example `http://192.168.1.10:18650`) and a technician account.

<details>
<summary><b>Running without Docker, HTTPS, backups and development</b></summary>

#### Running the binary

```sh
export SMARTLDAR_DB_URL='postgres://smartldar:password@127.0.0.1:5432/smartldar'
export SMARTLDAR_DATA=/var/lib/smartldar
smartldar serve
```

The database schema is upgraded at start-up. A systemd unit and a Windows start script are in `deploy/linux` and `deploy/windows`. To serve it publicly, put it behind an HTTPS reverse proxy and set `SMARTLDAR_PUBLIC_URL` to the `https://` address. Backups, restores, upgrades and AI setup are described in [docs/deploy-guide.md](docs/deploy-guide.md) (Chinese).

#### Development

Go 1.26, Node.js 22+, pnpm 10 and PostgreSQL 14+; Flutter for the mobile app. See [CONTRIBUTING.md](CONTRIBUTING.md) for the development setup, tests and conventions.

</details>

---

## Features

<details>
<summary><b>Show all features</b></summary>

| Area | Features |
|---|---|
| **Inventory and drawings** | • Plants, units, areas, groups and components, with site photos and component drawings; photos are versioned<br>• Spreadsheet import: AI maps columns to fields, a person reviews before the import<br>• Past survey records from a Table B.2 sheet: preview first, values and times as in the sheet, marked as imported, a batch can be withdrawn as a whole<br>• Inaccessible and exempt components carry their reason and evidence; whether an exemption holds is judged by the clauses of the standards the unit follows<br>• Auto-marking (preview): AI finds the components to register on a site photo, a person confirms each one<br>• Equipment categories; a new unit can start from a unit template (the open-source edition includes a crude distillation example) |
| **Surveys** | • Plans and tasks at the frequencies the standards require, assigned to technicians<br>• Offline mobile surveys with EXPEC 3100 (Wi-Fi) and THB8021 (Bluetooth), plus a simulator for training<br>• Dwell time, net readings, dilution factor, flame-out warnings; visual inspection of inaccessible components<br>• Device signatures; records cannot be edited, only voided with a reason; phone clock drift is recorded |
| **Repairs** | • A leak opens a repair order with first-attempt and repair deadlines from the applicable standard<br>• Repair attempts, re-tests, delay requests and approvals, overdue flags<br>• Leak analysis over one to five years: leak rates by quarter, component type and unit, components that keep leaking, repairs in time, and whether each repair method holds |
| **Quality control** | • Pre-survey zero and span checks, background readings<br>• Calibration gas expiry and instrument calibration reminders<br>• Compliance self-check: survey frequency, complete records, dwell time, survey intervals, reused photos, overdue repairs, each with its rule |
| **Emissions and reports** | • Accounting per chapter 10 of the draft HJ 1230 amendment: correlation equations, or average emission factors with the reason when data is not valid<br>• Totals by year and quarter, by unit and component type; an estimate of the environmental tax to check against the filed figures<br>• Emission estimate from component counts alone, without an inventory<br>• Appendix B ledger (Excel) and Appendix D annual report (Word, PDF optional)<br>• Word template engine: three general templates, upload your own (macros, embedded objects and external links are rejected), certification seal |
| **AI** | • Side-panel assistant, digital employees (archivist, dispatcher, QC officer, accountant), regulation library<br>• AI changes are drafts that people approve one by one; MCP endpoint<br>• Any OpenAI-compatible API, cloud or self-hosted; monthly usage limit |
| **Platform** | • Tenant isolation, roles, read-only portal for client plants<br>• Standard packs: layering, strictest value, signature checks<br>• Change sets: custom fields, entities, rules, reports, assistant skills; dry run, approve, publish, roll back<br>• Hash-chained audit log, backup and restore, Chinese and English, light and dark themes |

</details>

---

## Architecture

- `server/`: the Go server, a single binary with the web app built in. `internal/ldar` holds inventory, surveys, repairs and QC; `internal/emission` the emission accounting (with golden test cases); `internal/report` and `internal/docxtpl` reports and Word templates; `internal/ai`, `internal/agent` and `internal/kb` the assistant, digital employees and regulation library; `internal/ext` change sets.
- `web/`: the Vue 3, Element Plus and ECharts single-page app.
- `mobile/`: the Flutter app (Android first), which works offline on a local database and uploads when connected.
- `deploy/`: Dockerfile, Compose, Linux and Windows samples, release script.
- `eval/`: the auto-marking evaluation set: description, annotations and scripts.

<details>
<summary><b>Main environment variables</b></summary>

| Variable | Meaning |
|---|---|
| `SMARTLDAR_DB_URL` | PostgreSQL connection string (required) |
| `SMARTLDAR_DATA` | Data directory: photos, attachments, external standard packs, report files |
| `SMARTLDAR_ADDR` | Listen address, default `:18650` |
| `SMARTLDAR_PUBLIC_URL` | Public address behind a reverse proxy; `https://` turns on secure cookies |
| `SMARTLDAR_AI_BASE_URL` / `_API_KEY` / `_MODEL` / `_VISION_MODEL` | OpenAI-compatible model API; leave empty to run without AI |
| `SMARTLDAR_AI_MONTHLY_TOKENS` | Monthly AI usage limit, 0 for none |
| `SMARTLDAR_ADMIN_PASSWORD` | Password used by `admin create` and `seed-demo` |

The full list is in [docs/deploy-guide.md](docs/deploy-guide.md).

</details>

### Documentation

Most documents are in Chinese.

| Document | Contents |
|---|---|
| [docs/user-manual.md](docs/user-manual.md) | User manual |
| [docs/deploy-guide.md](docs/deploy-guide.md) | Deployment: Docker and binaries, environment, AI, backup, restore, upgrade, HTTPS |
| [docs/guide-customization.md](docs/guide-customization.md) | Customisation: fields, entities, rules, reports |
| [docs/report-auto-marking.md](docs/report-auto-marking.md) | Auto-marking evaluation (synthetic photos) |
| [docs/instruments.md](docs/instruments.md) | Instrument protocols |
| [docs/mobile-api.md](docs/mobile-api.md) | Mobile API |
| [docs/performance.md](docs/performance.md) | Performance: 100,000 components, five years of records |
| [docs/editions.md](docs/editions.md) | Scope of the open-source and commercial editions |
| [CHANGELOG.md](CHANGELOG.md) | Changes |

### Limitations

- The HJ 1230 amendment that the emission accounting follows is still a draft for comments; the accounting will follow the final text once it is published.
- Auto-marking is a preview. On 30 synthetic photos with 405 components it found 71.4% of the components with 72.8% precision, below the acceptance thresholds, and the reference annotations were made by a language model without human review. See the [evaluation report](docs/report-auto-marking.md). That is why every component it proposes must be confirmed by a person.
- Emission accounting, the emission estimate and the tax estimate are for checking data and finding problems; they are not a basis for filing, nor a way to pay less tax.

---

## Open-source and commercial editions

| | Open-source edition | Commercial edition |
|---|---|---|
| Version | Free under the AGPL-3.0 | Same version numbers, released together |
| Compliance core and AI | Inventory, drawings, surveys, repairs, QC, self-check, emission accounting, annual report; all AI features | Same |
| Regulations | National standards; the standard pack format, so you can write your own | Provincial packs for Shanghai, Jiangsu, Zhejiang, Guangdong, Henan, Shandong, Tianjin and Hebei, with updates |
| Regulator exports | — | Guangdong 2016 reporting tables 1 to 6, Yangtze River Delta 310007 Appendix C |
| Unit and report templates | Three general report templates and a crude distillation example | Refinery unit templates (11 unit types), industry and provincial report templates |
| Customisation | Hand-written change sets: dry run, approve, publish, roll back | Plus an assistant that drafts a change set from one sentence and runs it as a dry run |
| Instrument drivers | EXPEC 3100, THB8021 | Plus Thermo Fisher TVA2020, LDARtools phx42, with more to come |
| Mobile app | Source and the open-source Android app | Commercial Android app (with the commercial drivers) |
| Licence and services | AGPL-3.0; community support (GitHub issues) | Commercial licence (closed-source integration, hosted services); implementation, maintenance, custom development |

The commercial code is not in this repository. Both editions use the same database schema, so you can switch between them without migrating data.

## Getting SmartLDAR

- **Self-hosted, open source**: follow the [quick start](#quick-start) and run it on your own server under the AGPL-3.0.
- **Commercial edition and licensing**: for provincial packs, regulator exports, more instrument drivers, or to integrate SmartLDAR into closed-source products or offer it as a hosted service without the AGPL obligations, see [COMMERCIAL-LICENSE.md](COMMERCIAL-LICENSE.md), the [product page](https://www.honeymeta.com/smartldar/), or write to `dev@honeymeta.com`. There is no online trial; use the [Windows trial](#try-it-on-windows) or book a demo.

## Roadmap and contributing

- **Roadmap**: an acceptance test of auto-marking on real site photos; updating the accounting once the HJ 1230 amendment is final; more instrument drivers and provincial packs.
- **Contributing**: read [CONTRIBUTING.md](CONTRIBUTING.md) and the [code of conduct](CODE_OF_CONDUCT.md) before opening issues or sending fixes, translations or standard packs; first-time contributors sign the [CLA](CLA.md); report security issues privately as described in [SECURITY.md](SECURITY.md).

## Licence

Copyright (C) 2026 蜂元科技（郑州）有限责任公司 (HoneyMeta Technology (Zhengzhou) Co., Ltd.)

SmartLDAR is licensed under the **GNU Affero General Public License v3.0 or later** ([LICENSE](LICENSE)). Third-party components are listed in [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md). The names "HoneyMeta", "蜂元", "SmartLDAR" and "蜂元智能LDAR", the logo and the illustrations are not licensed under the AGPL; see [NOTICE](NOTICE).
