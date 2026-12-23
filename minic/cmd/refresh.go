package cmd

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/spf13/cobra"
	miniflux "miniflux.app/v2/client"
)

func init() {
	root.AddCommand(&cobra.Command{
		Use:   "refresh",
		Short: "Refresh erroring feeds",
		RunE:  refresh,
	})
}

func getFeeds() (miniflux.Feeds, error) {
	allFeeds, err := client.Feeds()
	if err != nil {
		return nil, err
	}

	var feeds miniflux.Feeds
	for _, f := range allFeeds {
		if f.ParsingErrorCount >= 10 {
			feeds = append(feeds, f)
		}
	}

	return feeds, nil
}

var userAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:140.0) Gecko/20100101 Firefox/140.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15",
	"Feedly/1.0 (+http://www.feedly.com/fetcher.html; like FeedFetcher-Google)",
	"", // Miniflux default
}

func nextUserAgent(current string) string {
	i := slices.Index(userAgents, current)
	if i >= 0 {
		return userAgents[(i+1)%len(userAgents)]
	}
	return userAgents[0]
}

func refresh(cmd *cobra.Command, args []string) error {
	feeds, err := getFeeds()
	if err != nil {
		return err
	}

	slog.Info("refreshing errored feeds", "count", len(feeds))
	for _, f := range feeds {
		err := client.RefreshFeed(f.ID)
		if err != nil {
			slog.Warn("error refreshing feed", "title", f.Title, "error", err)
		} else {
			fmt.Print(".")
		}
	}
	fmt.Println()

	feeds, err = getFeeds()
	if err != nil {
		return err
	}

	slog.Info("cycling user agent for errored feeds", "count", len(feeds))
	for _, f := range feeds {
		ua := nextUserAgent(f.UserAgent)
		_, err := client.UpdateFeed(f.ID, &miniflux.FeedModificationRequest{UserAgent: &ua})
		if err != nil {
			slog.Warn("error cycling user agent", "title", f.Title, "error", err)
		} else {
			fmt.Print(".")
		}
	}
	fmt.Println()

	return nil
}
