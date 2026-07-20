package cmd

import (
	"fmt"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search the web using a search engine",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		engine, _ := cmd.Flags().GetString("engine")
		news, _ := cmd.Flags().GetBool("news")

		ctx, cancel, err := withTabContext(cmd, 60*time.Second)
		if err != nil {
			return err
		}
		defer cancel()

		if err := chromedp.Run(ctx, browser.Search(query, engine, news)); err != nil {
			return fmt.Errorf("検索に失敗しました: %w", err)
		}

		fmt.Println("OK")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)

	searchCmd.Flags().String("engine", "google", "Search engine (google, bing, perplexity)")
	searchCmd.Flags().Bool("news", false, "Use the news vertical when supported by the selected engine")
	addTabFlag(searchCmd)
}
