---
applyTo: "app/web/src/**/*.ts,app/web/src/**/*.tsx"
---

- `any` を使わない。`console.log` を残さない。`innerHTML` を使わない
- サーバーとの型と通信は `src/api.ts` に集める
- 書式は Prettier（`app/web/.prettierrc.json`）。確かめるのは `cd app/web && npx tsc --noEmit && npx vitest run`
