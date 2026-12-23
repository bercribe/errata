package cmd

import (
	"bufio"
	"fmt"
	"log/slog"
	"strings"

	"github.com/spf13/cobra"
	miniflux "miniflux.app/v2/client"
)

func init() {
	var categoryID int64

	c := &cobra.Command{
		Use:   "purge-shorts",
		Short: "Remove shorts for feeds in a category",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("category-id") {
				var err error
				if categoryID, err = pickCategory(); err != nil {
					return err
				}
			}
			return purgeShorts(cmd, categoryID)
		},
	}
	c.Flags().Int64VarP(&categoryID, "category-id", "c", 0, "category ID")
	root.AddCommand(c)
}

func purgeShorts(cmd *cobra.Command, categoryID int64) error {
	const limit = 200

	res, err := client.CategoryEntries(categoryID, &miniflux.Filter{
		Status: miniflux.EntryStatusUnread,
		Limit:  limit,
	})
	if err != nil {
		return fmt.Errorf("listing entries: %w", err)
	}
	if len(res.Entries) == limit {
		slog.Warn("hit article limit", "limit", limit)
	}

	feeds := map[int64]*miniflux.Feed{}
	shorts := map[int64][]int64{}
	for _, e := range res.Entries {
		if strings.Contains(e.URL, "shorts") {
			feeds[e.Feed.ID] = e.Feed
			shorts[e.Feed.ID] = append(shorts[e.Feed.ID], e.ID)
		}
	}

	input := bufio.NewScanner(cmd.InOrStdin())
	for id, feed := range feeds {
		fmt.Printf("purge %s shorts? ", feed.Title)
		if !input.Scan() {
			return input.Err()
		}
		if !strings.HasPrefix(strings.ToLower(input.Text()), "y") {
			continue
		}

		newURL := strings.Replace(feed.FeedURL, "channel_id=UC", "playlist_id=UULF", 1)
		if newURL == feed.FeedURL {
			return fmt.Errorf("failed to transform feed URL: %s", feed.FeedURL)
		}
		if _, err := client.UpdateFeed(id, &miniflux.FeedModificationRequest{FeedURL: &newURL}); err != nil {
			return fmt.Errorf("updating feed %q: %w", feed.Title, err)
		}
		if err := client.UpdateEntries(shorts[id], miniflux.EntryStatusRead); err != nil {
			return fmt.Errorf("marking %q shorts read: %w", feed.Title, err)
		}
	}
	return nil
}
