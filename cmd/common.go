package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/spf13/cobra"
)

const defaultChromeHost = "127.0.0.1:9222"

func addTabFlag(cmd *cobra.Command) {
	cmd.Flags().Int("tab", -1, "Tab index (explicit --tab 0 = first tab, omitted = last-used tab if available)")
	cmd.Flags().String("tab-fallback", "", "Fallback strategy when explicit --tab is missing (supported: first)")
}

func withTabContext(cmd *cobra.Command, timeout time.Duration) (context.Context, context.CancelFunc, error) {
	tabIndex, preferLastUsed, fallbackFirst, err := resolveTabSelection(cmd)
	if err != nil {
		return nil, nil, err
	}

	ctx, cancel, err := browser.AttachToTabByIndexWithFallback(defaultChromeHost, tabIndex, preferLastUsed, fallbackFirst)
	if err != nil {
		return nil, nil, fmt.Errorf("ブラウザへの接続に失敗しました: %w", err)
	}

	ctx, cancelTimeout := context.WithTimeout(ctx, timeout)
	combinedCancel := func() {
		cancelTimeout()
		cancel()
	}

	return ctx, combinedCancel, nil
}

func resolveTabSelection(cmd *cobra.Command) (int, bool, bool, error) {
	tabIndex, err := cmd.Flags().GetInt("tab")
	if err != nil {
		return 0, false, false, err
	}
	tabFallback, err := cmd.Flags().GetString("tab-fallback")
	if err != nil {
		return 0, false, false, err
	}
	fallbackFirst := false
	switch tabFallback {
	case "":
	case "first":
		fallbackFirst = true
	default:
		return 0, false, false, fmt.Errorf("--tab-fallback は \"first\" のみ対応しています")
	}
	if !cmd.Flags().Changed("tab") {
		return 0, true, false, nil
	}
	if tabIndex < 0 {
		return 0, false, false, fmt.Errorf("--tab は 0 以上で指定してください")
	}
	return tabIndex, false, fallbackFirst, nil
}
