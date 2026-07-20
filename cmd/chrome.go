package cmd

import (
	"fmt"
	"os"
)

func resolveChromePath() (string, error) {
	if fromEnv := os.Getenv("KWD_CHROME_PATH"); fromEnv != "" {
		if isExecutableFile(fromEnv) {
			return fromEnv, nil
		}
		return "", fmt.Errorf("KWD_CHROME_PATHが実行可能ファイルではありません: %s", fromEnv)
	}

	candidates := []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/usr/bin/google-chrome",
		"/usr/bin/google-chrome-stable",
		"/snap/bin/chromium",
	}
	for _, path := range candidates {
		if isExecutableFile(path) {
			return path, nil
		}
	}
	return "", fmt.Errorf("Google Chromeのパスを特定できませんでした")
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode().Perm()&0111 != 0
}
