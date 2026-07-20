package cmd

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
	"github.com/spf13/cobra"
)

var clickCmd = &cobra.Command{
	Use:   "click",
	Short: "Click an element by XPath",
	RunE: func(cmd *cobra.Command, args []string) error {
		xpath, _ := cmd.Flags().GetString("xpath")
		label, _ := cmd.Flags().GetString("label")
		ref, _ := cmd.Flags().GetString("ref")
		labelContains, _ := cmd.Flags().GetBool("label-contains")
		firstMatch, _ := cmd.Flags().GetBool("first-match")
		waitMode, _ := cmd.Flags().GetString("wait")
		waitAfterRaw, _ := cmd.Flags().GetString("wait-after")
		waitTimeout, _ := cmd.Flags().GetDuration("wait-timeout")
		waitPoll, _ := cmd.Flags().GetDuration("wait-poll")
		strictWait, _ := cmd.Flags().GetBool("strict-wait")

		waitSpec, err := parseWaitAfter(waitAfterRaw)
		if err != nil {
			return err
		}

		ctx, cancel, err := withTabContext(cmd, 30*time.Second)
		if err != nil {
			return err
		}
		defer cancel()

		targetXPath, err := resolveActionTargetXPath(ctx, xpath, label, ref, labelContains, firstMatch)
		if err != nil {
			return err
		}

		before := postClickSnapshot{}
		if waitSpec.mode == waitAfterTextChange {
			before, err = capturePostClickSnapshot(ctx)
			if err != nil {
				return fmt.Errorf("クリック前スナップショット取得に失敗しました: %w", err)
			}
		}
		beforeDiff, err := captureActionSnapshot(ctx, targetXPath)
		if err != nil {
			return fmt.Errorf("クリック前差分スナップショット取得に失敗しました: %w", err)
		}

		// Build actions
		// Wait for element if requested
		if waitMode == "visible" {
			if err := chromedp.Run(ctx, chromedp.WaitVisible(targetXPath, chromedp.BySearch)); err != nil {
				return fmt.Errorf("クリック前待機に失敗しました: %w", err)
			}
		}

		var tracker *networkIdleTracker
		if waitSpec.mode == waitAfterNetworkIdle {
			tracker, err = newNetworkIdleTracker(ctx)
			if err != nil {
				return err
			}
			tracker.Start()
			defer tracker.Stop()
		}

		if err := chromedp.Run(ctx, browser.HumanClick(targetXPath)); err != nil {
			return fmt.Errorf("要素が見つかりません。`kwd read` でXPathを確認してください: %w", err)
		}

		if err := waitAfterClickWithTracker(ctx, waitSpec, waitTimeout, waitPoll, before, tracker); err != nil {
			var timeoutErr waitAfterTimeoutError
			if errors.As(err, &timeoutErr) && !strictWait {
				afterDiff, snapErr := captureActionSnapshot(ctx, targetXPath)
				diffText := "diff-unavailable"
				if snapErr == nil {
					diffText = summarizeActionDiff(beforeDiff, afterDiff)
				}
				if targetID, idErr := browser.CurrentTargetID(); idErr == nil {
					_ = browser.ClearSnapshotState(targetID)
				}
				fmt.Fprintln(os.Stderr, timeoutErr.Error())
				fmt.Printf("OK_WITH_WAIT_TIMEOUT | diff: %s\n", diffText)
				return nil
			}
			return err
		}

		afterDiff, err := captureActionSnapshot(ctx, targetXPath)
		if err != nil {
			return fmt.Errorf("クリック後差分スナップショット取得に失敗しました: %w", err)
		}
		if targetID, idErr := browser.CurrentTargetID(); idErr == nil {
			_ = browser.ClearSnapshotState(targetID)
		}
		fmt.Printf("OK | diff: %s\n", summarizeActionDiff(beforeDiff, afterDiff))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(clickCmd)

	clickCmd.Flags().String("xpath", "", "XPath of the element to click")
	clickCmd.Flags().String("label", "", "Label text to resolve target element")
	clickCmd.Flags().String("ref", "", "Saved ref from `kwd read --refs`")
	clickCmd.Flags().Bool("label-contains", false, "Use partial match for --label")
	clickCmd.Flags().Bool("first-match", false, "Use first candidate when --label matches multiple elements")
	addTabFlag(clickCmd)
	clickCmd.Flags().String("wait", "", "Wait mode: 'visible'")
	clickCmd.Flags().String("wait-after", "none", "Post-click wait mode: none|dom-stable|network-idle|selector:<css>|xpath:<xpath>|text-change:<text>")
	clickCmd.Flags().Duration("wait-timeout", 5*time.Second, "Timeout for --wait-after")
	clickCmd.Flags().Duration("wait-poll", 250*time.Millisecond, "Polling interval for --wait-after")
	clickCmd.Flags().Bool("strict-wait", false, "Return non-zero exit when --wait-after times out")
}
