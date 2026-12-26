package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"dingdong-pipeline-range/backend/cli"
	"dingdong-pipeline-range/backend/cliconfig"
	"dingdong-pipeline-range/backend/server"
)

func main() {
	args := os.Args[1:]
	if isServeInvocation(args) {
		if len(args) > 0 && args[0] == "serve" {
			args = args[1:]
		}
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		host := fs.String("host", "127.0.0.1", "监听地址（默认仅本机回环）")
		port := fs.Int("port", 18090, "监听端口")
		recCap := fs.Int("record-capacity", 200, "检查台记录环形缓冲容量")
		logCap := fs.Int("log-capacity", 2000, "运行日志环形缓冲容量（≥1000）")
		cliMode := fs.String("cli", "auto", "CLI 控制面开关：auto|on|off（默认 auto：按环境变量/配置文件/构建默认）")
		cliConfig := fs.String("cli-config", "", "CLI 控制面 YAML 配置文件路径（默认 <UserConfigDir>/dingdong/pipeline-range/cli.yaml）")
		cliToken := fs.String("cli-token", "", "非回环远程访问 token（去空白后长度须 ≥16）")
		cliTokenFile := fs.String("cli-token-file", "", "从文件读取远程访问 token")
		cliRemote := fs.Bool("cli-remote", false, "开启非回环远程访问（必须配置有效 token）")
		args = normalizeBoolFlagArgs(args, "cli-remote")
		_ = fs.Parse(args)

		seen := map[string]bool{}
		fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })
		cfg, err := cliconfig.Resolve(cliconfig.Options{
			ConfigPath: *cliConfig, ConfigPathSet: seen["cli-config"],
			CLI: *cliMode, CLISet: seen["cli"],
			Remote: *cliRemote, RemoteSet: seen["cli-remote"],
			Token: *cliToken, TokenSet: seen["cli-token"],
			TokenFile: *cliTokenFile, TokenFileSet: seen["cli-token-file"],
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "CLI 控制面配置错误: %v\n", err)
			os.Exit(2)
		}

		srv := server.New(server.Config{
			Host: *host, Port: *port, RecordCapacity: *recCap, LogCapacity: *logCap, CLI: cfg,
		})
		if err := srv.ListenAndServe(); err != nil {
			fmt.Fprintf(os.Stderr, "服务启动失败: %v\n", err)
			os.Exit(1)
		}
		return
	}
	os.Exit(cli.Run(args, os.Stdout, os.Stderr))
}

func isServeInvocation(args []string) bool {
	if len(args) == 0 || args[0] == "serve" {
		return true
	}
	if strings.HasPrefix(args[0], "-") {
		return !cli.IsCLIInvocation(args)
	}
	return false
}

func normalizeBoolFlagArgs(args []string, name string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if (arg == "--"+name || arg == "-"+name) && i+1 < len(args) {
			next := strings.ToLower(args[i+1])
			if next == "true" || next == "false" || next == "1" || next == "0" {
				out = append(out, arg+"="+next)
				i++
				continue
			}
		}
		out = append(out, arg)
	}
	return out
}
