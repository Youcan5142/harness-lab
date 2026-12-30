import { defineConfig } from "@playwright/test";

// E2E：本物のGoサーバー＋ビルド済みの画面を立ち上げて、ブラウザで操作する。夜間の段で回す。
export default defineConfig({
  testDir: "./e2e",
  timeout: 30_000,
  reporter: [["list"], ["json", { outputFile: "e2e-results.json" }]],
  use: {
    baseURL: "http://127.0.0.1:8099",
    trace: "retain-on-failure",
    video: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  webServer: {
    command: "go run ../api/cmd/server -addr 127.0.0.1:8099 -static dist",
    url: "http://127.0.0.1:8099/api/health",
    reuseExistingServer: false,
    timeout: 120_000,
  },
});
