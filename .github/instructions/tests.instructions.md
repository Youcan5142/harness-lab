---
applyTo: "**/*_test.go,app/web/src/**/*.test.ts,app/web/src/**/*.test.tsx,app/web/e2e/**,app/web/explore/**,tickets/**"
excludeAgent: "code-review"
---

これらはテスト（Bombadil の性質 app/web/explore/ を含む）とチケット（仕様）なので、作業中に変更しない。テストが間違っていそうなら、どこが食い違うかをPRの説明に書いて止まる。直すのは人。
