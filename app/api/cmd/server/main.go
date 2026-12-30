// サンプルアプリのサーバー。APIと、ビルド済みのReact画面（app/web/dist）を1つのポートで出す。
//
//	go run ./app/api/cmd/server -addr :8080 -static app/web/dist
package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"harness-sample/app/api/internal/httpapi"
)

func main() {
	addr := flag.String("addr", ":8080", "待ち受けるアドレス")
	static := flag.String("static", "app/web/dist", "画面のファイルを置いたフォルダ（空なら出さない）")
	flag.Parse()

	srv := &http.Server{Addr: *addr, Handler: httpapi.NewHandler(*static), ReadHeaderTimeout: 5 * time.Second}
	slog.Info("サーバーを起動します", "addr", *addr, "static", *static)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("サーバーが止まりました", "err", err)
		os.Exit(1)
	}
}
