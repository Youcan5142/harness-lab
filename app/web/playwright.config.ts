import { defineConfig } from "@playwright/test";

// E2E：本物のGoサーバー＋ビルド済みの画面を立ち上げて、ブラウザで操作する。夜間の段と record の段で回す。
// 通ったテストも含めて、操作の動画・トレース・最後の画面を残す（人は録画を見て判断する。工場が証拠フォルダに写す）。
// パソコンの幅（desktop）とスマホの幅（phone）の両方で回す。見た目は人がスマホの幅の画面写真で見る。
// ブラウザを自分で用意した環境では、FACTORY_CHROMIUM にその実行ファイルを入れる。
declare const process: { env: Record<string, string | undefined> };
const executablePath = process.env.FACTORY_CHROMIUM;
export default defineConfig({
  testDir: "./e2e",
  timeout: 30_000,
  reporter: [["list"], ["json", { outputFile: "e2e-results.json" }]],
  use: {
    baseURL: "http://127.0.0.1:8099",
    trace: "on",
    video: "on",
    screenshot: "on",
    launchOptions: executablePath ? { executablePath, args: ["--no-sandbox"] } : {},
  },
  projects: [
    { name: "desktop", use: { viewport: { width: 1280, height: 800 } } },
    {
      name: "phone",
      use: { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true },
    },
  ],
  webServer: {
    command: "go run ../api/cmd/server -addr 127.0.0.1:8099 -static dist",
    url: "http://127.0.0.1:8099/api/health",
    reuseExistingServer: false,
    timeout: 120_000,
  },
});
