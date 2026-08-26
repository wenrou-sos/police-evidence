// Package config 负责加载并校验应用配置。
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 是应用运行所需的全部配置。
type Config struct {
	Addr         string
	ScanInterval time.Duration
	LogLevel     slog.Level
}

// Default 返回安全的开发默认配置。
func Default() Config {
	return Config{
		Addr:         "127.0.0.1:8080",
		ScanInterval: 60 * time.Second,
		LogLevel:     slog.LevelInfo,
	}
}

// Load 从环境变量加载配置，缺失时使用默认值，非法值返回错误。
func Load() (Config, error) {
	cfg := Default()
	if addr := strings.TrimSpace(os.Getenv("EVIDENCE_ADDR")); addr != "" {
		cfg.Addr = addr
	}
	if raw := strings.TrimSpace(os.Getenv("EVIDENCE_SCAN_INTERVAL")); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds <= 0 {
			return Config{}, fmt.Errorf("config: EVIDENCE_SCAN_INTERVAL 必须是正整数秒: %q", raw)
		}
		cfg.ScanInterval = time.Duration(seconds) * time.Second
	}
	if raw := strings.TrimSpace(os.Getenv("EVIDENCE_LOG_LEVEL")); raw != "" {
		level, err := parseLevel(raw)
		if err != nil {
			return Config{}, err
		}
		cfg.LogLevel = level
	}
	return cfg, nil
}

func parseLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("config: 不支持的日志级别 %q", raw)
	}
}
