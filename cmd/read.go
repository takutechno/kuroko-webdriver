package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"
	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
	"github.com/spf13/cobra"
)

var readCmd = &cobra.Command{
	Use:   "read",
	Short: "Read the current page as simplified JSON",
	Long:  `Connects to the running Chrome instance and extracts a token-efficient JSON representation of the DOM.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		xpath, _ := cmd.Flags().GetString("xpath")
		summary, _ := cmd.Flags().GetBool("summary")
		interactiveOnly, _ := cmd.Flags().GetBool("interactive-only")
		compact, _ := cmd.Flags().GetBool("compact")
		maxDepth, _ := cmd.Flags().GetInt("max-depth")
		includeRefs, _ := cmd.Flags().GetBool("refs")

		if summary && (xpath != "" || interactiveOnly || compact || maxDepth > 0 || includeRefs) {
			return fmt.Errorf("--summary は --xpath / --interactive-only / --compact / --max-depth / --refs と同時に指定できません")
		}
		if maxDepth < 0 {
			return fmt.Errorf("--max-depth は 0 以上で指定してください")
		}

		ctx, cancel, err := withTabContext(cmd, 30*time.Second)
		if err != nil {
			return err
		}
		defer cancel()

		var resultJSON string
		var action chromedp.Action
		if summary {
			action = vision.ExtractSummary(&resultJSON)
		} else {
			action = vision.ExtractDOMWithOptions(&resultJSON, vision.DOMExtractOptions{
				XPath:           xpath,
				InteractiveOnly: interactiveOnly,
				MaxDepth:        maxDepth,
			})
		}

		err = chromedp.Run(ctx,
			action,
		)
		if err != nil {
			return fmt.Errorf("DOMの抽出に失敗しました: %w", err)
		}

		if summary {
			fmt.Println(resultJSON)
			return nil
		}

		var nodes []readNode
		if err := json.Unmarshal([]byte(resultJSON), &nodes); err != nil {
			return fmt.Errorf("DOM JSONの解析に失敗しました: %w", err)
		}

		nodes = filterReadNodes(nodes, interactiveOnly, maxDepth, compact)

		targetID, err := browser.CurrentTargetID()
		if err != nil {
			return fmt.Errorf("現在タブの取得に失敗しました: %w", err)
		}

		if includeRefs {
			identity, err := extractCurrentPageIdentity(ctx)
			if err != nil {
				return fmt.Errorf("ページ識別情報の取得に失敗しました: %w", err)
			}
			snapshotID := buildSnapshotID()
			refs := assignSnapshotRefs(nodes, snapshotID)
			if err := browser.SaveSnapshotState(targetID, browser.SnapshotState{
				SnapshotID:       snapshotID,
				URL:              identity.URL,
				Title:            identity.Title,
				BodyTextLength:   identity.BodyTextLength,
				InteractiveCount: identity.InteractiveCount,
				Refs:             refs,
			}); err != nil {
				return fmt.Errorf("snapshot state の保存に失敗しました: %w", err)
			}
			output, err := json.Marshal(readSnapshotOutput{
				SnapshotID: snapshotID,
				NodeCount:  len(nodes),
				Nodes:      nodes,
			})
			if err != nil {
				return fmt.Errorf("DOM JSONの整形に失敗しました: %w", err)
			}
			fmt.Println(string(output))
			return nil
		}

		if err := browser.ClearSnapshotState(targetID); err != nil {
			return fmt.Errorf("snapshot state のクリアに失敗しました: %w", err)
		}
		output, err := json.Marshal(nodes)
		if err != nil {
			return fmt.Errorf("DOM JSONの整形に失敗しました: %w", err)
		}
		fmt.Println(string(output))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(readCmd)

	addTabFlag(readCmd)
	readCmd.Flags().String("xpath", "", "Scope extraction to XPath")
	readCmd.Flags().Bool("summary", false, "Return lightweight page summary (url/title/iframe/main candidates)")
	readCmd.Flags().Bool("interactive-only", false, "Return only interactive elements")
	readCmd.Flags().Bool("compact", false, "Return a smaller node shape for lower token usage")
	readCmd.Flags().Int("max-depth", 0, "Limit traversal depth from the selected root (0 = unlimited)")
	readCmd.Flags().Bool("refs", false, "Attach reusable refs and save snapshot state for --ref")
}
