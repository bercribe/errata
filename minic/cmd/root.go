package cmd

import (
	"minic/internal/config"
	"os"

	"github.com/spf13/cobra"
	miniflux "miniflux.app/v2/client"
)

var verbose bool
var client *miniflux.Client
var root = &cobra.Command{Use: "minic", Short: "Miniflux utilities",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		client = miniflux.NewClient(cfg.URL, cfg.APIKey)
		return nil
	},
}

func init() {
	root.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
}

func Execute() {
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
