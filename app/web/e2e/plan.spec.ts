import { test, expect } from "@playwright/test";

// 本物のGoサーバーにつないだ画面を、人と同じようにブラウザで操作する
test("サブネットを調べると使える範囲が出る", async ({ page }) => {
  await page.goto("/");
  await page.getByLabel("サブネット（CIDR）").fill("192.168.50.0/26");
  await page.getByRole("button", { name: "調べる" }).click();
  const table = page.getByRole("table", { name: "サブネットの情報" });
  await expect(table).toContainText("192.168.50.1 〜 192.168.50.62");
  await expect(table).toContainText("62 台");
});

test("読めない入力はエラーを出す", async ({ page }) => {
  await page.goto("/");
  await page.getByLabel("サブネット（CIDR）").fill("192.168.50.0");
  await page.getByRole("button", { name: "調べる" }).click();
  await expect(page.getByRole("alert")).toContainText("プレフィックス長");
});
