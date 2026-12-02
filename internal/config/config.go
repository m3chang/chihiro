// Package config 讀寫千巡的使用者設定檔。
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

type Config struct {
	ApifyToken string   `json:"apifyToken,omitempty"`
	Keywords   []string `json:"keywords,omitempty"` // 海巡關鍵字
}

// Path 回傳設定檔位置，例如 Linux 上為 ~/.config/chihiro/config.json。
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "chihiro", "config.json"), nil
}

// DBPath 回傳海巡結果資料庫位置：
//   - Windows：%LocalAppData%\chihiro\posts.db（不放 Roaming，避免漫遊設定檔同步會持續變大的資料庫）
//   - 其他系統：與設定檔同目錄，例如 ~/.config/chihiro/posts.db
func DBPath() (string, error) {
	if runtime.GOOS == "windows" {
		if d := os.Getenv("LocalAppData"); d != "" {
			return filepath.Join(d, "chihiro", "posts.db"), nil
		}
	}
	p, err := Path()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(p), "posts.db"), nil
}

// Load 讀取設定；檔案不存在時回傳空設定。
func Load() (Config, error) {
	var c Config
	p, err := Path()
	if err != nil {
		return c, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}

// Save 寫入設定。檔案內含 API token，權限設為 0600。
func Save(c Config) error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
