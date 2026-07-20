package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
	"github.com/spf13/cobra"
)

var captureCmd = &cobra.Command{
	Use:   "capture",
	Short: "Capture a screenshot of the current page",
	Long:  `Captures a screenshot and saves it to a file. Use --full for full page screenshot.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fullPage, _ := cmd.Flags().GetBool("full")
		output, _ := cmd.Flags().GetString("output")
		xpath, _ := cmd.Flags().GetString("xpath")
		ref, _ := cmd.Flags().GetString("ref")
		fitContent, _ := cmd.Flags().GetBool("fit-content")
		padding, _ := cmd.Flags().GetInt("padding")
		minWidth, _ := cmd.Flags().GetInt("min-width")
		minHeight, _ := cmd.Flags().GetInt("min-height")
		dpr, _ := cmd.Flags().GetFloat64("dpr")
		maxBytes, _ := cmd.Flags().GetInt("max-bytes")
		maxCaptures, _ := cmd.Flags().GetInt("max-captures")
		taskID, _ := cmd.Flags().GetString("task-id")
		budgetFile, _ := cmd.Flags().GetString("budget-file")
		tabIndex, _ := cmd.Flags().GetInt("tab")

		// Attach to tab
		ctx, cancel, err := withTabContext(cmd, 30*time.Second)
		if err != nil {
			return err
		}
		defer cancel()

		targetXPath := ""
		if strings.TrimSpace(xpath) != "" || strings.TrimSpace(ref) != "" {
			targetXPath, err = resolveActionTargetXPath(ctx, xpath, "", ref, false, false)
			if err != nil {
				return err
			}
		}

		if targetXPath != "" && fullPage {
			return fmt.Errorf("--full と --xpath は同時に指定できません")
		}
		if fitContent && targetXPath == "" {
			return fmt.Errorf("--fit-content は --xpath または --ref 指定時のみ使用できます")
		}
		if dpr < 1 || dpr > 3 {
			return fmt.Errorf("--dpr は 1.0 〜 3.0 の範囲で指定してください")
		}
		if maxCaptures > 0 && strings.TrimSpace(taskID) == "" {
			return fmt.Errorf("--max-captures を使う場合は --task-id を指定してください")
		}

		if maxCaptures > 0 {
			st, err := loadCaptureBudget(budgetFile)
			if err != nil {
				return fmt.Errorf("capture budget の読み込みに失敗しました: %w", err)
			}
			key := captureBudgetKey(taskID, tabIndex)
			if st.Counts[key] >= maxCaptures {
				return fmt.Errorf("capture上限に達しました: task-id=%s tab=%d used=%d limit=%d", taskID, tabIndex, st.Counts[key], maxCaptures)
			}
		}

		var buf []byte
		var action chromedp.Action
		var waitAction chromedp.Action
		if targetXPath != "" {
			if fitContent {
				action = vision.CaptureElementByXPathFit(&buf, targetXPath, padding, minWidth, minHeight)
			} else {
				action = vision.CaptureElementByXPath(&buf, targetXPath)
			}
			waitAction = chromedp.WaitVisible(targetXPath, chromedp.BySearch)
		} else if fullPage {
			action = vision.CaptureFullPage(&buf)
			waitAction = chromedp.WaitVisible("body", chromedp.ByQuery)
		} else {
			action = vision.CaptureViewport(&buf)
			waitAction = chromedp.WaitVisible("body", chromedp.ByQuery)
		}

		if err := chromedp.Run(ctx,
			vision.ForceDeviceScaleFactor(dpr),
			waitAction,
			chromedp.Sleep(500*time.Millisecond),
			action,
		); err != nil {
			return fmt.Errorf("スクリーンショットの取得に失敗しました: %w", err)
		}
		if maxBytes > 0 && len(buf) > maxBytes {
			return fmt.Errorf("出力サイズが上限を超えました: %d bytes > %d bytes", len(buf), maxBytes)
		}

		// Write to file
		if err := os.WriteFile(output, buf, 0600); err != nil {
			return fmt.Errorf("ファイルの保存に失敗しました: %w", err)
		}

		// Print absolute path
		absPath, err := filepath.Abs(output)
		if err != nil {
			absPath = output
		}

		if maxCaptures > 0 {
			st, err := loadCaptureBudget(budgetFile)
			if err != nil {
				return fmt.Errorf("capture budget の読み込みに失敗しました: %w", err)
			}
			key := captureBudgetKey(taskID, tabIndex)
			st.Counts[key]++
			if err := saveCaptureBudget(budgetFile, st); err != nil {
				return fmt.Errorf("capture budget の保存に失敗しました: %w", err)
			}
		}
		fmt.Println(absPath)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(captureCmd)

	captureCmd.Flags().Bool("full", false, "Capture full page screenshot")
	captureCmd.Flags().String("output", "screenshot.png", "Output file path")
	addTabFlag(captureCmd)
	captureCmd.Flags().String("xpath", "", "Capture only the element matched by XPath")
	captureCmd.Flags().String("ref", "", "Saved ref from `kwd read --refs`")
	captureCmd.Flags().Bool("fit-content", false, "Capture element with padding and minimum size constraints (requires --xpath)")
	captureCmd.Flags().Int("padding", 16, "Padding (px) for --fit-content")
	captureCmd.Flags().Int("min-width", 320, "Minimum clip width (px) for --fit-content")
	captureCmd.Flags().Int("min-height", 180, "Minimum clip height (px) for --fit-content")
	captureCmd.Flags().Float64("dpr", 1.0, "Device pixel ratio (1.0-3.0)")
	captureCmd.Flags().Int("max-bytes", 0, "Fail if PNG size exceeds this limit (0 = unlimited)")
	captureCmd.Flags().Int("max-captures", 0, "Max captures per task/tab (0 = unlimited, requires --task-id)")
	captureCmd.Flags().String("task-id", "", "Task identifier used with --max-captures")
	captureCmd.Flags().String("budget-file", defaultCaptureBudgetFile(), "Path to capture budget state file")
}
