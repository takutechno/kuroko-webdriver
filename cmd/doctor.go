package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type doctorCheck struct {
	name    string
	ok      bool
	details string
	action  string
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "実行環境を診断する",
	Long:  "kwd / Chrome / 9222ポートの状態をチェックし、問題がある場合は修正アクションを案内します。",
	RunE: func(cmd *cobra.Command, args []string) error {
		checks := []doctorCheck{
			checkKWDBinary(),
			checkChromeExists(),
			checkPortReachable(defaultChromeHost),
			checkExistingChromeConflict(defaultChromeHost),
		}

		hasFailure := false
		for _, c := range checks {
			if c.ok {
				fmt.Printf("[OK] %s: %s\n", c.name, c.details)
				continue
			}
			hasFailure = true
			fmt.Printf("[NG] %s: %s\n", c.name, c.details)
			if c.action != "" {
				fmt.Printf("     修正: %s\n", c.action)
			}
		}

		if hasFailure {
			return fmt.Errorf("診断で問題が見つかりました")
		}
		fmt.Println("診断OK: 実行環境に問題は見つかりませんでした。")
		return nil
	},
}

func checkKWDBinary() doctorCheck {
	exe, err := os.Executable()
	if err != nil {
		return doctorCheck{
			name:    "kwdバイナリ実行可否",
			ok:      false,
			details: "実行中バイナリのパスを取得できません",
			action:  "kwdを再ビルドし、実行権限を確認してください（例: chmod +x ./bin/kwd）。",
		}
	}
	if !isExecutableFile(exe) {
		return doctorCheck{
			name:    "kwdバイナリ実行可否",
			ok:      false,
			details: fmt.Sprintf("実行権限が不足しています: %s", exe),
			action:  fmt.Sprintf("`chmod +x %s` を実行してください。", exe),
		}
	}
	return doctorCheck{
		name:    "kwdバイナリ実行可否",
		ok:      true,
		details: fmt.Sprintf("実行可能です (%s)", exe),
	}
}

func checkChromeExists() doctorCheck {
	chromePath, err := resolveChromePath()
	if err != nil {
		return doctorCheck{
			name:    "Chromeの存在",
			ok:      false,
			details: "Google Chrome 実行ファイルが見つかりません",
			action:  "Chromeをインストールするか、`KWD_CHROME_PATH` にChrome実行ファイルを指定してください。",
		}
	}
	return doctorCheck{
		name:    "Chromeの存在",
		ok:      true,
		details: fmt.Sprintf("検出: %s", chromePath),
	}
}

func checkPortReachable(host string) doctorCheck {
	conn, err := net.DialTimeout("tcp", host, 1*time.Second)
	if err != nil {
		return doctorCheck{
			name:    "9222ポート到達性",
			ok:      false,
			details: fmt.Sprintf("%s に接続できません", host),
			action:  "まず `kwd start` を実行し、起動後に再度 `kwd doctor` を実行してください。",
		}
	}
	_ = conn.Close()

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://%s/json/version", host))
	if err != nil {
		return doctorCheck{
			name:    "9222ポート到達性",
			ok:      false,
			details: "TCP接続は成功しましたが、DevTools endpointへ到達できません",
			action:  "Chromeを再起動してください。改善しない場合は9222を利用中の別プロセスを停止してください。",
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return doctorCheck{
			name:    "9222ポート到達性",
			ok:      false,
			details: fmt.Sprintf("/json/version が HTTP %d を返しました", resp.StatusCode),
			action:  "9222を利用中のプロセスを確認し、`kwd start` で起動し直してください。",
		}
	}
	body, _ := io.ReadAll(resp.Body)
	var v browserVersionResponse
	if err := json.Unmarshal(body, &v); err != nil || v.WebSocketDebuggerURL == "" {
		return doctorCheck{
			name:    "9222ポート到達性",
			ok:      false,
			details: "/json/version の応答形式がDevTools互換ではありません",
			action:  "Chromeを --remote-debugging-port=9222 付きで起動してください（`kwd start` 推奨）。",
		}
	}

	return doctorCheck{
		name:    "9222ポート到達性",
		ok:      true,
		details: "DevTools endpoint へ接続できます",
	}
}

func checkExistingChromeConflict(host string) doctorCheck {
	userHome, err := os.UserHomeDir()
	if err != nil {
		return doctorCheck{
			name:    "既存Chromeとの競合",
			ok:      false,
			details: "ホームディレクトリを取得できません",
			action:  "シェルのHOME設定を確認してください。",
		}
	}

	profileDir := filepath.Join(userHome, "Library/Application Support/kuroko-webdriver/ChromeProfile")
	if err := ensurePrivateDir(profileDir); err != nil {
		return doctorCheck{
			name:    "既存Chromeとの競合",
			ok:      false,
			details: fmt.Sprintf("専用プロファイルディレクトリが利用できません: %s", err.Error()),
			action:  fmt.Sprintf("%s の権限を確認してください。", profileDir),
		}
	}

	lockFile := filepath.Join(profileDir, "SingletonLock")
	if _, err := os.Stat(lockFile); err == nil {
		return doctorCheck{
			name:    "既存Chromeとの競合",
			ok:      false,
			details: "専用プロファイルが他プロセスによりロックされている可能性があります",
			action:  "既存の `kwd start` で起動したChromeを終了し、再実行してください。",
		}
	}

	if isLikelyNonChromeEndpoint(host) {
		return doctorCheck{
			name:    "既存Chromeとの競合",
			ok:      false,
			details: "9222でChrome以外のプロセスが応答している可能性があります",
			action:  "9222を利用中のプロセスを停止し、`kwd start` を実行してください。",
		}
	}

	return doctorCheck{
		name:    "既存Chromeとの競合",
		ok:      true,
		details: "明確な競合は検出されませんでした",
	}
}

func isLikelyNonChromeEndpoint(host string) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://%s/json/version", host))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return !strings.Contains(string(body), "Chrome/")
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
