package cmd

import (
	"fmt"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
	"github.com/spf13/cobra"
)

var typeCmd = &cobra.Command{
	Use:   "type",
	Short: "Type text into an element by XPath",
	RunE: func(cmd *cobra.Command, args []string) error {
		xpath, _ := cmd.Flags().GetString("xpath")
		label, _ := cmd.Flags().GetString("label")
		ref, _ := cmd.Flags().GetString("ref")
		labelContains, _ := cmd.Flags().GetBool("label-contains")
		firstMatch, _ := cmd.Flags().GetBool("first-match")
		text, _ := cmd.Flags().GetString("text")

		ctx, cancel, err := withTabContext(cmd, 30*time.Second)
		if err != nil {
			return err
		}
		defer cancel()

		targetXPath, err := resolveActionTargetXPath(ctx, xpath, label, ref, labelContains, firstMatch)
		if err != nil {
			return err
		}

		beforeDiff, err := captureActionSnapshot(ctx, targetXPath)
		if err != nil {
			return fmt.Errorf("入力前差分スナップショット取得に失敗しました: %w", err)
		}

		if err := chromedp.Run(ctx, browser.Type(targetXPath, text)); err != nil {
			return fmt.Errorf("要素が見つかりません。`kwd read` でXPathを確認してください: %w", err)
		}

		afterDiff, err := captureActionSnapshot(ctx, targetXPath)
		if err != nil {
			return fmt.Errorf("入力後差分スナップショット取得に失敗しました: %w", err)
		}
		if targetID, idErr := browser.CurrentTargetID(); idErr == nil {
			_ = browser.ClearSnapshotState(targetID)
		}

		fmt.Printf("OK | diff: %s\n", summarizeActionDiff(beforeDiff, afterDiff))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(typeCmd)

	typeCmd.Flags().String("xpath", "", "XPath of the element to type into")
	typeCmd.Flags().String("label", "", "Label text to resolve target element")
	typeCmd.Flags().String("ref", "", "Saved ref from `kwd read --refs`")
	typeCmd.Flags().Bool("label-contains", false, "Use partial match for --label")
	typeCmd.Flags().Bool("first-match", false, "Use first candidate when --label matches multiple elements")
	typeCmd.Flags().String("text", "", "Text to type")
	addTabFlag(typeCmd)
	typeCmd.MarkFlagRequired("text")
}
