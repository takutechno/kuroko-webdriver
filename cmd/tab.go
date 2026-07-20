package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
	"github.com/spf13/cobra"
)

type tabInfo struct {
	Index int    `json:"index"`
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type tabListOutput struct {
	Tabs []tabInfo `json:"tabs"`
}

type tabNewOutput struct {
	Index int    `json:"index"`
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

var tabCmd = &cobra.Command{
	Use:   "tab",
	Short: "Inspect or manage browser tabs",
}

var tabListCmd = &cobra.Command{
	Use:   "list",
	Short: "List browser tabs as JSON",
	RunE: func(cmd *cobra.Command, args []string) error {
		tabs, err := browser.ListTabs(defaultChromeHost)
		if err != nil {
			return fmt.Errorf("タブ一覧の取得に失敗しました: %w", err)
		}
		out := tabListOutput{Tabs: make([]tabInfo, 0, len(tabs))}
		for i, tab := range tabs {
			out.Tabs = append(out.Tabs, tabInfo{
				Index: i,
				ID:    tab.ID,
				Title: tab.Title,
				URL:   tab.URL,
			})
		}
		return printJSON(out)
	},
}

var tabNewCmd = &cobra.Command{
	Use:   "new",
	Short: "Create a new tab",
	RunE: func(cmd *cobra.Command, args []string) error {
		urlStr, _ := cmd.Flags().GetString("url")
		target, err := browser.CreateTab(defaultChromeHost, urlStr)
		if err != nil {
			return fmt.Errorf("新規タブの作成に失敗しました: %w", err)
		}

		tabs, err := browser.ListTabs(defaultChromeHost)
		if err != nil {
			return fmt.Errorf("作成後のタブ一覧取得に失敗しました: %w", err)
		}

		out := tabNewOutput{
			Index: -1,
			ID:    target.ID,
			Title: target.Title,
			URL:   target.URL,
		}
		for i, tab := range tabs {
			if tab.ID == target.ID {
				out.Index = i
				out.Title = tab.Title
				out.URL = tab.URL
				break
			}
		}
		return printJSON(out)
	},
}

var tabResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Navigate the selected tab to about:blank",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel, err := withTabContext(cmd, 30*time.Second)
		if err != nil {
			return err
		}
		defer cancel()

		if err := chromedp.Run(ctx, browser.Navigate("about:blank")); err != nil {
			return fmt.Errorf("タブのリセットに失敗しました: %w", err)
		}
		return printJSON(map[string]any{
			"ok":  true,
			"url": "about:blank",
		})
	},
}

func init() {
	rootCmd.AddCommand(tabCmd)
	tabCmd.AddCommand(tabListCmd)
	tabCmd.AddCommand(tabNewCmd)
	tabCmd.AddCommand(tabResetCmd)

	tabNewCmd.Flags().String("url", "about:blank", "Initial URL for the new tab")
	addTabFlag(tabResetCmd)
}

func printJSON(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}
