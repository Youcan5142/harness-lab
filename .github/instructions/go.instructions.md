---
applyTo: "app/api/**/*.go"
---

- `internal` の下では画面に出力しない（`fmt.Print*`・`log.Fatal` 禁止）。エラーは `fmt.Errorf` で返し、文に入力値を入れる
- `time.Sleep` を使わない
- 書式は `gofmt`。確かめるのは `go vet ./app/...` と `go test -count=1 ./app/...`
- 禁止パターンの正本は `harness/banned-patterns.json`（エラー文に直し方が書いてある）
