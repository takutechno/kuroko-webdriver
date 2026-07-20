package cmd

import (
	"fmt"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
	"github.com/spf13/cobra"
)

var extractCmd = &cobra.Command{
	Use:   "extract",
	Short: "Extract minimal text content by XPath",
	Long:  "Extracts innerText for nodes matched by XPath and returns compact JSON.",
	RunE: func(cmd *cobra.Command, args []string) error {
		xpath, _ := cmd.Flags().GetString("xpath")
		ref, _ := cmd.Flags().GetString("ref")
		maxLegacy, _ := cmd.Flags().GetInt("max")
		maxChars, _ := cmd.Flags().GetInt("max-chars")
		maxNodes, _ := cmd.Flags().GetInt("max-nodes")
		trimWhitespace, _ := cmd.Flags().GetBool("trim-whitespace")
		dedupe, _ := cmd.Flags().GetBool("dedupe")

		if !cmd.Flags().Changed("max-chars") {
			maxChars = maxLegacy
		}

		ctx, cancel, err := withTabContext(cmd, 30*time.Second)
		if err != nil {
			return err
		}
		defer cancel()

		targetXPath, err := resolveActionTargetXPath(ctx, xpath, "", ref, false, false)
		if err != nil {
			return err
		}

		var resultJSON string
		err = chromedp.Run(ctx,
			vision.ExtractTextByXPathWithOptions(&resultJSON, targetXPath, vision.ExtractTextOptions{
				MaxChars:       maxChars,
				MaxNodes:       maxNodes,
				TrimWhitespace: trimWhitespace,
				Dedupe:         dedupe,
			}),
		)
		if err != nil {
			return fmt.Errorf("抽出に失敗しました: %w", err)
		}

		fmt.Println(resultJSON)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(extractCmd)

	addTabFlag(extractCmd)
	extractCmd.Flags().String("xpath", "", "XPath to extract")
	extractCmd.Flags().String("ref", "", "Saved ref from `kwd read --refs`")
	extractCmd.Flags().Int("max", 1000, "Max characters per node")
	extractCmd.Flags().Int("max-chars", 0, "1ノードあたりの最大文字数（未指定時は --max を使用）")
	extractCmd.Flags().Int("max-nodes", 0, "抽出ノード上限（0=無制限）")
	extractCmd.Flags().Bool("trim-whitespace", false, "連続空白を圧縮して前後空白を除去")
	extractCmd.Flags().Bool("dedupe", false, "同一テキストの重複を除外")
}
