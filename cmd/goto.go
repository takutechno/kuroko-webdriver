package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
	"github.com/spf13/cobra"
)

var gotoCmd = &cobra.Command{
	Use:   "goto [url]",
	Short: "Navigate to a specific URL",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		urlStr := args[0]
		waitMode, _ := cmd.Flags().GetString("wait")

		ctx, cancel, err := withTabContext(cmd, 60*time.Second)
		if err != nil {
			return err
		}
		defer cancel()

		if err := runGotoNavigation(ctx, urlStr, waitMode); err != nil {
			return fmt.Errorf("ナビゲーションに失敗しました: %w", err)
		}

		fmt.Println("OK")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(gotoCmd)

	addTabFlag(gotoCmd)
	gotoCmd.Flags().String("wait", "", "Wait mode: 'load' or 'networkidle'")
}

func runGotoNavigation(ctx context.Context, urlStr, waitMode string) error {
	var tracker *networkIdleTracker
	var err error

	if waitMode == "networkidle" {
		tracker, err = newNetworkIdleTracker(ctx)
		if err != nil {
			return err
		}
		tracker.Start()
		defer tracker.Stop()
	}

	if err := chromedp.Run(ctx, browser.Navigate(urlStr)); err != nil {
		return err
	}

	switch waitMode {
	case "":
		return nil
	case "load":
		return chromedp.Run(ctx, chromedp.WaitReady("body"))
	case "networkidle":
		return waitAfterClickWithTracker(
			ctx,
			waitAfterSpec{mode: waitAfterNetworkIdle},
			10*time.Second,
			250*time.Millisecond,
			postClickSnapshot{},
			tracker,
		)
	default:
		return fmt.Errorf("不明な --wait モードです: %s", waitMode)
	}
}
