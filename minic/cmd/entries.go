package cmd

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"
	miniflux "miniflux.app/v2/client"
)

func init() {
	var categoryID int64

	c := &cobra.Command{
		Use:   "entries",
		Short: "List unread entries in a category",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("category-id") {
				var err error
				if categoryID, err = pickCategory(); err != nil {
					return err
				}
			}
			return categoryEntries(categoryID)
		},
	}
	c.Flags().Int64VarP(&categoryID, "category-id", "c", 0, "category ID")
	root.AddCommand(c)
}

func categoryEntries(categoryID int64) error {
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

	for _, e := range res.Entries {
		if verbose {
			fmt.Printf("%s - %s (%s)\n", e.Date.Format("2006-01-02"), e.Title, e.URL)
		} else {
			fmt.Println(e.URL)
		}
	}
	return nil
}
