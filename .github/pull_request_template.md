## What this changes

<!-- Short description and the reason for the change. Link the issue: Fixes #123 -->

## How it was tested

<!-- Commands you ran, e.g. go test ./... (server), pnpm build (web), node tests/i18n-check.mjs, flutter test (mobile) -->

## Checklist

- [ ] Schema changes come with a new migration in `server/internal/db/migrations/`
- [ ] New user-visible texts are translated (`node tests/i18n-check.mjs`; mobile: `lib/l10n/app_en.arb`)
- [ ] Rule or accounting changes cite the standard and clause, and come with test cases
- [ ] No secrets, tokens, real survey data, customer names or personal data in code, fixtures, screenshots or recordings
- [ ] I have signed the [CLA](https://github.com/HoneyMeta/SmartLDAR/blob/main/CLA.md) (the CLA bot asks on your first pull request)
