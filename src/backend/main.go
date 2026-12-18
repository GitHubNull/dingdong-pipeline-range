package main

import (
	"flag"
	"fmt"
	"os"

	"dingdong-pipeline-range/backend/cli"
	"dingdong-pipeline-range/backend/server"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "serve" || (len(args) > 0 && args[0] != "" && args[0][0] == '-') {
		if len(args) > 0 && args[0] == "serve" {
			args = args[1:]
		}
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		host := fs.String("host", "127.0.0.1", "监听地址（默认仅本机回环）")
		port := fs.Int("port", 18090, "监听端口")
		recCap := fs.Int("record-capacity", 200, "检查台记录环形缓冲容量")
		logCap := fs.Int("log-capacity", 2000, "运行日志环形缓冲容量（≥1000）")
		_ = fs.Parse(args)
		srv := server.New(server.Config{Host: *host, Port: *port, RecordCapacity: *recCap, LogCapacity: *logCap})
		if err := srv.ListenAndServe(); err != nil {
			fmt.Fprintf(os.Stderr, "服务启动失败: %v\n", err)
			os.Exit(1)
		}
		return
	}
	os.Exit(cli.Run(args, os.Stdout, os.Stderr))
}
