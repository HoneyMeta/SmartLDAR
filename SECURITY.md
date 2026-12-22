# Security policy

## Reporting a vulnerability

Please do not report security problems in public issues, pull requests or discussions.

Use one of these private channels:

- GitHub: **Security → Report a vulnerability** on https://github.com/HoneyMeta/SmartLDAR (private vulnerability
  reporting), or
- e-mail **dev@honeymeta.com** with the subject `SECURITY: <short description>`.

Include what you can of the following:

- the affected version or commit, and how SmartLDAR was deployed (Docker Compose, single executable, operating
  system, PostgreSQL version);
- the component (API endpoint, web page, mobile app, MCP endpoint, instrument connection, standard pack, report
  export);
- steps to reproduce, a proof of concept, and the impact you expect;
- whether the problem is already public.

What happens next:

- We confirm receipt within 3 working days.
- We send a first assessment (accepted or not, severity, planned fix) within 10 working days.
- We agree a disclosure date with you. By default we publish an advisory when a fixed release is available, and no
  later than 90 days after the report. We credit you in the advisory unless you prefer not to be named.

## Supported versions

Security fixes go into the latest release and the default branch. Older releases are not patched; upgrade to the
latest release (the database schema is upgraded automatically when the server starts). Customers with a commercial
support agreement get fixes according to their agreement.

## Deployment notes

These are known properties of the software, not vulnerabilities. Please take them into account before you report.

- **No default accounts.** The first administrator is created with `smartldar admin create`; the password comes from
  `SMARTLDAR_ADMIN_PASSWORD`. `smartldar seed-demo` loads fictional demo data with demo users whose password is
  `SMARTLDAR_ADMIN_PASSWORD` or, if that is not set, a random one. Do not load demo data into a production database.
- **HTTPS.** SmartLDAR serves plain HTTP and listens on `127.0.0.1:18650` by default (the Docker image listens on
  all interfaces inside the container). When it is reachable beyond a trusted network, put it behind a reverse proxy
  with TLS and set `SMARTLDAR_PUBLIC_URL` to the `https://` address users open; secure cookies (Secure flag and HSTS)
  then turn on by default. With `SMARTLDAR_PUBLIC_URL` set, browser requests that change data, sign-in included, must
  carry that address as their `Origin`. The mobile app should only connect over HTTPS outside a test network.
- **Sign-in attempts.** After 5 failed sign-ins a user name is locked for 15 minutes. There is no limit per client
  address; rate-limit `/api/auth/login` at the reverse proxy if the server is exposed to the internet.
- **Sessions and CSRF.** Web sessions use an HttpOnly, SameSite=Lax cookie that expires after 12 hours. Requests that
  change data and authenticate with the cookie must carry the `X-SmartLDAR` header. Mobile sessions last 30 days;
  each terminal registers an Ed25519 key and signs the detection records it uploads.
- **API tokens and MCP.** API tokens act with the permissions and data scope of the user who created them. The MCP
  endpoint (`/api/mcp`, and `smartldar mcp` for stdio clients) authenticates with these tokens. Treat a token like a
  password and revoke tokens you no longer use.
- **Audit log.** The audit log is hash-chained and `smartldar audit verify` checks the chain. This makes later
  changes to past rows detectable; it does not replace database access control and backups.
- **AI features.** AI features are off until a model endpoint is configured (`SMARTLDAR_AI_BASE_URL`,
  `SMARTLDAR_AI_MODEL`). When they are on, prompts that contain business data (point lists, photos for automatic
  point marking, report figures) are sent to that endpoint. Use an endpoint you trust, or a self-hosted model. AI
  never creates or changes detection values, times, detectors, instruments or calibration data, and its drafts
  wait for a person to confirm them.
- **Standard packs.** A standard pack applies to every organization on the server, so only an administrator of the
  first organization (the server owner) can install or remove one; each change is recorded in the audit log. A pack is shown as signed only when `pack.yaml.sig` is a valid signature by a trusted key; check the source
  of unsigned packs before installing them.
- **Profiler.** `SMARTLDAR_PPROF` starts Go's profiler for performance diagnosis. It is off by default and accepts
  only a loopback address.
- **Secrets.** Keep database passwords, model API keys and API tokens out of the repository and out of logs. Pass
  them as environment variables or through the `.env` file of the Docker Compose setup.
