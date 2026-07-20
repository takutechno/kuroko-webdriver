package cmd

import (
	"fmt"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/vision"

	"github.com/chromedp/chromedp"
	"github.com/spf13/cobra"
)

var searchResultsCmd = &cobra.Command{
	Use:   "search-results",
	Short: "Extract structured search results from the current page",
	RunE: func(cmd *cobra.Command, args []string) error {
		maxResults, _ := cmd.Flags().GetInt("max-results")
		includeDomains, _ := cmd.Flags().GetStringSlice("include-domains")
		excludeDomains, _ := cmd.Flags().GetStringSlice("exclude-domains")
		preferDomains, _ := cmd.Flags().GetStringSlice("prefer-domains")
		excludePatterns, _ := cmd.Flags().GetStringSlice("exclude-patterns")

		ctx, cancel, err := withTabContext(cmd, 30*time.Second)
		if err != nil {
			return err
		}
		defer cancel()

		var resultJSON string
		if err := chromedp.Run(ctx, vision.ExtractSearchResultsWithOptions(&resultJSON, vision.SearchResultsOptions{
			MaxResults:      maxResults,
			IncludeDomains:  includeDomains,
			ExcludeDomains:  excludeDomains,
			PreferDomains:   preferDomains,
			ExcludePatterns: excludePatterns,
		})); err != nil {
			return fmt.Errorf("検索結果の抽出に失敗しました: %w", err)
		}

		fmt.Println(resultJSON)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchResultsCmd)

	addTabFlag(searchResultsCmd)
	searchResultsCmd.Flags().Int("max-results", 10, "最大取得件数")
	searchResultsCmd.Flags().StringSlice("include-domains", nil, "これらのドメインだけを残す")
	searchResultsCmd.Flags().StringSlice("exclude-domains", nil, "除外するドメイン")
	searchResultsCmd.Flags().StringSlice("prefer-domains", nil, "優先表示するドメイン")
	searchResultsCmd.Flags().StringSlice("exclude-patterns", nil, "title/snippet/source/href に含まれると除外する文字列")
}
