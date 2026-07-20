package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "kwd",
	Version: version,
	Short:   "Kuroko WebDriver - Bridge between AI Agents and Chrome",
	Long: `Kuroko WebDriver (kwd) allows AI agents to read web pages as simplified JSON
and control a local Chrome instance via remote debugging protocol.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
