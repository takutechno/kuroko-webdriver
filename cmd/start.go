package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

// execCommand is a variable to allow mocking in tests
var execCommand = exec.Command
var waitForDevToolsReadyFunc = waitForDevToolsReady
var resolveChromePathFunc = resolveChromePath
var ensurePrivateDirFunc = ensurePrivateDir

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Launch Google Chrome with remote debugging enabled",
	Long:  `Launches a new instance of Google Chrome with --remote-debugging-port=9222 and a custom user data directory to avoid conflicts.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		chromePath, err := resolveChromePathFunc()
		if err != nil {
			return fmt.Errorf("Chromeの実行ファイルが見つかりません: %w", err)
		}
		waitReadyTimeout, _ := cmd.Flags().GetDuration("wait-ready-timeout")
		retry, _ := cmd.Flags().GetInt("retry")
		retryInterval, _ := cmd.Flags().GetDuration("retry-interval")

		// Get user home directory for data dir
		userHome, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("ホームディレクトリの取得に失敗しました: %w", err)
		}
		userDataDir := filepath.Join(userHome, "Library/Application Support/kuroko-webdriver/ChromeProfile")
		if err := ensurePrivateDirFunc(userDataDir); err != nil {
			return fmt.Errorf("Chrome専用プロファイルディレクトリを保護できません: %w", err)
		}

		userAgent, _ := cmd.Flags().GetString("user-agent")

		// Construct arguments
		chromeArgs := []string{
			"--remote-debugging-address=127.0.0.1",
			"--remote-debugging-port=9222",
			"--no-first-run",
			"--no-default-browser-check",
			fmt.Sprintf("--user-data-dir=%s", userDataDir),
			// Stealth flags
			"--disable-blink-features=AutomationControlled",
			"--exclude-switches=enable-automation",
			// Additional useful flags for automation
			"--flag-switches-begin", "--flag-switches-end",
		}

		if userAgent != "" {
			chromeArgs = append(chromeArgs, fmt.Sprintf("--user-agent=%s", userAgent))
		}

		chromeArgs = append(chromeArgs, "about:blank") // Start with a blank page

		for attempt := 0; attempt <= retry; attempt++ {
			c := execCommand(chromePath, chromeArgs...)
			devNull, _ := os.OpenFile(os.DevNull, os.O_RDWR, 0)
			if devNull != nil {
				c.Stdin = devNull
				c.Stdout = devNull
				c.Stderr = devNull
			}
			c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			if err := c.Start(); err != nil {
				if devNull != nil {
					_ = devNull.Close()
				}
				if attempt == retry {
					return fmt.Errorf("Chrome起動に失敗しました: %w", err)
				}
				time.Sleep(retryInterval)
				continue
			}
			if devNull != nil {
				_ = devNull.Close()
			}

			if err := waitForDevToolsReadyFunc(defaultChromeHost, waitReadyTimeout, retryInterval); err == nil {
				fmt.Println("Kuroko WebDriver is ready. DevTools endpoint (9222) に接続できます。")
				fmt.Printf("Chrome PID: %d\n", c.Process.Pid)
				_ = c.Process.Release()
				return nil
			} else {
				_ = c.Process.Kill()
				_ = c.Process.Release()
				if attempt == retry {
					return fmt.Errorf("Chromeは起動しましたがDevTools endpointの準備完了を確認できませんでした: %w", err)
				}
				time.Sleep(retryInterval)
			}
		}

		return nil
	},
}

func ensurePrivateDir(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	return os.Chmod(path, 0o700)
}

type browserVersionResponse struct {
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

func waitForDevToolsReady(host string, timeout, interval time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	var lastErr error
	readyStreak := 0

	for {
		if err := checkDevToolsReady(client, host); err == nil {
			readyStreak++
			if readyStreak >= 2 {
				return nil
			}
		} else {
			readyStreak = 0
			lastErr = err
		}

		if time.Now().After(deadline) {
			if lastErr != nil {
				return lastErr
			}
			return fmt.Errorf("timeout")
		}
		time.Sleep(interval)
	}
}

func checkDevToolsReady(client *http.Client, host string) error {
	resp, err := client.Get(fmt.Sprintf("http://%s/json/version", host))
	if err != nil {
		return err
	}
	body, readErr := io.ReadAll(resp.Body)
	resp.Body.Close()
	if readErr != nil {
		return readErr
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("/json/version returned HTTP %d", resp.StatusCode)
	}

	var version browserVersionResponse
	if err := json.Unmarshal(body, &version); err != nil {
		return err
	}
	if version.WebSocketDebuggerURL == "" {
		return fmt.Errorf("webSocketDebuggerUrlが取得できません")
	}

	targetResp, err := client.Get(fmt.Sprintf("http://%s/json", host))
	if err != nil {
		return err
	}
	defer targetResp.Body.Close()
	if targetResp.StatusCode != http.StatusOK {
		return fmt.Errorf("/json returned HTTP %d", targetResp.StatusCode)
	}
	return nil
}

func init() {
	rootCmd.AddCommand(startCmd)
	startCmd.Flags().String("user-agent", "", "Custom User-Agent string")
	startCmd.Flags().Duration("wait-ready-timeout", 10*time.Second, "DevTools endpointの準備完了を待つ最大時間")
	startCmd.Flags().Int("retry", 2, "Chrome起動+ready確認の再試行回数")
	startCmd.Flags().Duration("retry-interval", 500*time.Millisecond, "再試行間隔")
}
