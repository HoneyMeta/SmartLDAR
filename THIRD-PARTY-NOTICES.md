# Third-party notices

SmartLDAR (蜂元智能LDAR), Copyright (C) 2026 蜂元科技（郑州）有限责任公司 (HoneyMeta Technology (Zhengzhou) Co.,
Ltd.), is licensed under AGPL-3.0-or-later (see [LICENSE](LICENSE)). It builds on the open-source components listed
below. Each component is licensed under its own terms; the full license texts are included in the source of each
component (Go module cache, npm and pub packages) and, for the Docker image, in the installed Debian packages
(`/usr/share/doc/*/copyright`).

The lists cover everything that is compiled into the `smartldar` executable (Go modules and the embedded web UI)
and the direct dependencies of the mobile app. They were produced with `go list -deps ./cmd/smartldar` and
`pnpm licenses list --prod`; check them again with those commands after changing dependencies. Only permissive
licenses (MIT, BSD, Apache-2.0, ISC, 0BSD) are accepted for components that ship with SmartLDAR.

## Server (Go modules compiled into `smartldar`)

| Module | Version | License |
|---|---|---|
| github.com/expr-lang/expr | v1.18.2 | MIT |
| github.com/go-chi/chi/v5 | v5.5.0 | MIT |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause |
| github.com/jackc/pgx/v5 | v5.13.0 | MIT |
| github.com/jackc/pgpassfile | v1.0.0 | MIT |
| github.com/jackc/pgservicefile | v0.0.0-20240606120523-5a60cdf6a761 | MIT |
| github.com/jackc/puddle/v2 | v2.2.3 | MIT |
| github.com/xuri/excelize/v2 | v2.11.1 | BSD-3-Clause |
| github.com/xuri/efp | v0.0.3-0.20260924042702-217b81952dec | BSD-3-Clause |
| github.com/xuri/nfp | v0.0.2-0.20250530014748-2ddeb826f9a9 | BSD-3-Clause |
| github.com/richardlehane/mscfb | v1.0.9 | Apache-2.0 |
| github.com/richardlehane/msoleps | v1.0.6 | Apache-2.0 |
| github.com/tiendc/go-deepcopy | v1.7.2 | MIT |
| golang.org/x/crypto, image, net, sync, sys, text | v0.62.0, v0.49.0, v0.65.0, v0.25.0, v0.51.0, v0.45.0 | BSD-3-Clause |
| gopkg.in/yaml.v3 | v3.0.1 | MIT and Apache-2.0 |

The Go standard library and runtime (BSD-3-Clause, Copyright The Go Authors) are also compiled in.

## Windows trial package

The package `smartldar-<version>-windows-amd64-trial.zip` also contains, as separate programs and DLLs in `pgsql/`,
unmodified files of PostgreSQL 18 for Windows and of the libraries it uses: ICU, OpenSSL, libxml2, zlib, Zstandard,
LZ4, GNU libiconv, the GNU gettext runtime (both LGPL-2.1-or-later) and the Microsoft Visual C++ runtime. Their
licenses are in the package's `licenses/` folder ([source](deploy/windows/trial/licenses/README.txt)); the sources of
the two LGPL libraries are offered with each release as `smartldar-<version>-trial-lgpl-sources.zip`. None of them is
linked into `smartldar`.

## Web UI (bundled into `smartldar`)

Production dependencies of `web/` as reported by `pnpm licenses list --prod`. Some of them (the Vue compiler
packages, TypeScript, PostCSS) are only used while building and do not end up in the bundle.

| License | Packages |
|---|---|
| MIT | vue 3.5.13 (@vue/runtime-core, runtime-dom, reactivity, shared, server-renderer, compiler-core, compiler-dom, compiler-sfc, compiler-ssr 3.5.13), @vue/devtools-api 6.6.4, vue-router 4.5.0, vue-demi 0.14.10, element-plus 2.9.1, @element-plus/icons-vue 2.3.1, @vueuse/core, @vueuse/metadata, @vueuse/shared 9.13.0, @floating-ui/core 1.8.1, @floating-ui/dom 1.8.1, @floating-ui/utils 0.2.13, @sxzz/popperjs-es 2.11.8, @ctrl/tinycolor 3.6.1, async-validator 4.2.5, dayjs 1.11.13, escape-html 1.0.3, lodash 4.18.1, lodash-es 4.18.1, lodash-unified 1.0.3, memoize-one 6.0.0, @types/lodash 4.17.28, @types/lodash-es 4.17.12, @types/web-bluetooth 0.0.16, csstype 3.2.4, @babel/parser 7.29.21, @babel/types 7.29.20, @babel/helper-validator-identifier 7.29.20, @jridgewell/sourcemap-codec 1.6.0, estree-walker 2.0.2, magic-string 0.30.21, nanoid 3.3.20, postcss 8.5.35 |
| Apache-2.0 | echarts 5.5.1, typescript 5.6.3 |
| BSD-3-Clause | zrender 5.6.0, normalize-wheel-es 1.2.0, source-map-js 1.3.0 |
| BSD-2-Clause | entities 4.5.0 |
| ISC | picocolors 1.1.1 |
| 0BSD | tslib 2.3.0 |

Apache ECharts carries this notice: "Apache ECharts. Copyright 2017-2024 The Apache Software Foundation. This product
includes software developed at The Apache Software Foundation (https://www.apache.org/)."

## Mobile app (`mobile/`)

| License | Packages |
|---|---|
| BSD-3-Clause | Flutter SDK and flutter_localizations, intl, path, path_provider, http, crypto, camera, flutter_secure_storage, flutter_reactive_ble |
| MIT | drift, drift_flutter, uuid, permission_handler, geolocator |
| Apache-2.0 | cryptography |

Transitive dependencies are listed in `mobile/pubspec.lock`; see `mobile/README.md` for the dependency policy.

## Docker image (`deploy/Dockerfile`)

The image is based on `debian:bookworm-slim` and installs `ca-certificates`. With `WITH_PDF=1` it also installs
LibreOffice Writer (`libreoffice-writer-nogui`, MPL-2.0) and the Noto CJK fonts (`fonts-noto-cjk`, SIL Open Font
License 1.1), which SmartLDAR runs as a separate program to convert reports to PDF. They are not linked into
SmartLDAR. The `docker-compose.yml` runs the official `postgres:18-bookworm` image (PostgreSQL License) as a
separate container.

## Standards and regulations

The legal parameter library (`server/params/`) records numerical requirements (leak thresholds, detection
frequencies, repair deadlines, record retention) from Chinese national and provincial standards and regulations,
with their numbers and clauses as references. The texts of the standards are not included; obtain them from the
issuing authorities.

## Synthetic evaluation photos

The photos of the automatic point-marking evaluation set (`eval/`) were generated for this project with an image
model and are not included in the repository; `eval/manifest.json` records how each one was made.
