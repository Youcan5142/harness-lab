import { defineConfig } from "@playwright/test";

// 探索テスト（explore/）の設定。E2E（playwright.config.ts）とは別のポートと出力先で回す。
// 何も破れなかった長い操作の記録は大きいだけなので残さない。破れたら最後の画面とトレースを残す。
// ブラウザを自分で用意した環境では、FACTORY_CHROMIUM にその実行ファイルを入れる（E2E と同じ）。
declare const process: { env: Record<string, string | undefined> };
const executablePath = process.env.FACTORY_CHROMIUM;
export default defineConfig({
  testDir: "./explore",
  outputDir: "test-results-explore",
  reporter: [["list"], ["json", { outputFile: process.env.EXPLORE_REPORT ?? "explore-results.json" }]],
  use: {
    baseURL: "http://127.0.0.1:8098",
    // 録画・トレース・画面写真はテストの中で自分で撮る（歩き回る画面は、既定の page とは別に開くため）
    trace: "off",
    screenshot: "off",
    viewport: { width: 1280, height: 800 },
    launchOptions: executablePath ? { executablePath, args: ["--no-sandbox"] } : {},
  },
  webServer: {
    command: "go run ../api/cmd/server -addr 127.0.0.1:8098 -static dist",
    url: "http://127.0.0.1:8098/api/health",
    reuseExistingServer: false,
    timeout: 120_000,
  },
});
