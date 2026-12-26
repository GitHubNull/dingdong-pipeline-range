package cliconfig

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"dingdong-pipeline-range/backend/internal/buildinfo"

	"gopkg.in/yaml.v3"
)

const MinRemoteTokenLen = 16

// Config is the YAML/effective CLI control plane configuration (camelCase keys).
type Config struct {
	Version       int    `yaml:"version"`
	Enabled       *bool  `yaml:"enabled"`
	RemoteEnabled bool   `yaml:"remoteEnabled"`
	RemoteToken   string `yaml:"remoteToken"`
}

func BoolPtr(v bool) *bool { return &v }

func (c Config) IsEnabled() bool {
	if c.Enabled != nil {
		return *c.Enabled
	}
	return !buildinfo.IsProd()
}

func (c Config) EffectiveToken() string {
	return strings.TrimSpace(c.RemoteToken)
}

func (c Config) HasValidRemoteToken() bool {
	return len(c.EffectiveToken()) >= MinRemoteTokenLen
}

// DefaultConfigPath returns <os.UserConfigDir()>/dingdong/pipeline-range/cli.yaml.
func DefaultConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || strings.TrimSpace(dir) == "" {
		return ""
	}
	return filepath.Join(dir, "dingdong", "pipeline-range", "cli.yaml")
}

// LoadFile loads a YAML config file. A missing file yields zero-value defaults.
func LoadFile(path string) (Config, error) {
	var cfg Config
	path = strings.TrimSpace(path)
	if path == "" {
		return cfg, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("读取 CLI 配置文件 %s 失败: %w", path, err)
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return cfg, fmt.Errorf("解析 CLI 配置文件 %s 失败: %w", path, err)
	}
	if cfg.Version != 0 && cfg.Version != 1 {
		return cfg, fmt.Errorf("CLI 配置文件 %s 的 version=%d 不受支持（仅支持 1）", path, cfg.Version)
	}
	cfg.RemoteToken = strings.TrimSpace(cfg.RemoteToken)
	return cfg, nil
}

// Options carries startup flags for Resolve; *Set booleans distinguish unset from zero values.
type Options struct {
	ConfigPath    string
	ConfigPathSet bool
	CLI           string
	CLISet        bool
	Remote        bool
	RemoteSet     bool
	Token         string
	TokenSet      bool
	TokenFile     string
	TokenFileSet  bool
	LookupEnv     func(string) (string, bool)
}

// Resolve merges startup flags > environment > config file > build default.
func Resolve(opts Options) (Config, error) {
	lookup := opts.LookupEnv
	if lookup == nil {
		lookup = os.LookupEnv
	}
	env := func(key string) (string, bool) {
		v, ok := lookup(key)
		v = strings.TrimSpace(v)
		if !ok || v == "" {
			return "", false
		}
		return v, true
	}

	path := ""
	switch {
	case opts.ConfigPathSet && strings.TrimSpace(opts.ConfigPath) != "":
		path = strings.TrimSpace(opts.ConfigPath)
	default:
		if v, ok := env("DINGDONG_CLI_CONFIG"); ok {
			path = v
		} else {
			path = DefaultConfigPath()
		}
	}
	fileCfg, err := LoadFile(path)
	if err != nil {
		return Config{}, err
	}
	if fileCfg.Version == 0 {
		fileCfg.Version = 1
	}

	enabled := !buildinfo.IsProd()
	if fileCfg.Enabled != nil {
		enabled = *fileCfg.Enabled
	}
	if raw, ok := env("DINGDONG_CLI"); ok {
		v, override, err := parseEnabled(raw)
		if err != nil {
			return Config{}, fmt.Errorf("环境变量 DINGDONG_CLI=%q 无效: %w", raw, err)
		}
		if override {
			enabled = v
		}
	}
	if opts.CLISet {
		v, override, err := parseCLIFlag(opts.CLI)
		if err != nil {
			return Config{}, err
		}
		if override {
			enabled = v
		}
	}

	remote := fileCfg.RemoteEnabled
	if raw, ok := env("DINGDONG_CLI_REMOTE"); ok {
		v, err := parseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("环境变量 DINGDONG_CLI_REMOTE=%q 无效: %w", raw, err)
		}
		remote = v
	}
	if opts.RemoteSet {
		remote = opts.Remote
	}

	token := ""
	if remote {
		token, err = resolveToken(opts, env, fileCfg)
		if err != nil {
			return Config{}, err
		}
		if len(token) < MinRemoteTokenLen {
			if opts.RemoteSet && opts.Remote {
				return Config{}, fmt.Errorf("显式启用 --cli-remote 但 token 去空白后长度不足 %d（当前 %d）", MinRemoteTokenLen, len(token))
			}
			return Config{}, fmt.Errorf("远程访问已启用（remoteEnabled=true）但 token 去空白后长度不足 %d（当前 %d）", MinRemoteTokenLen, len(token))
		}
	}

	return Config{
		Version:       fileCfg.Version,
		Enabled:       BoolPtr(enabled),
		RemoteEnabled: remote,
		RemoteToken:   token,
	}, nil
}

func resolveToken(opts Options, env func(string) (string, bool), fileCfg Config) (string, error) {
	if opts.TokenSet {
		if v := strings.TrimSpace(opts.Token); v != "" {
			return v, nil
		}
	}
	if opts.TokenFileSet {
		if p := strings.TrimSpace(opts.TokenFile); p != "" {
			return readTokenFile(p)
		}
	}
	if v, ok := env("DINGDONG_CLI_TOKEN"); ok {
		return v, nil
	}
	if p, ok := env("DINGDONG_CLI_TOKEN_FILE"); ok {
		return readTokenFile(p)
	}
	return strings.TrimSpace(fileCfg.RemoteToken), nil
}

func readTokenFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取 token 文件 %s 失败: %w", path, err)
	}
	return strings.TrimSpace(string(raw)), nil
}

func parseCLIFlag(raw string) (bool, bool, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "", "auto":
		return false, false, nil
	case "on", "true", "1":
		return true, true, nil
	case "off", "false", "0":
		return false, true, nil
	default:
		return false, false, fmt.Errorf("参数 --cli 值无效: %q（可用 auto|on|off）", raw)
	}
}

func parseEnabled(raw string) (bool, bool, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "auto":
		return false, false, nil
	case "1", "true", "on":
		return true, true, nil
	case "0", "false", "off":
		return false, true, nil
	default:
		return false, false, fmt.Errorf("仅支持 1/0/true/false/on/off")
	}
}

func parseBool(raw string) (bool, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "1", "true", "on":
		return true, nil
	case "0", "false", "off":
		return false, nil
	default:
		return false, fmt.Errorf("仅支持 1/0")
	}
}
