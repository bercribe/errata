package cmd

import (
	"fmt"

	"charm.land/huh/v2"
	miniflux "miniflux.app/v2/client"
)

func pick(title string, options []huh.Option[int64]) (int64, error) {
	if len(options) == 0 {
		return 0, fmt.Errorf("%s: nothing to choose from", title)
	}
	var id int64
	err := huh.NewSelect[int64]().
		Title(title).
		Options(options...).
		Height(15).
		Value(&id).
		Run()
	return id, err
}

func pickCategory() (int64, error) {
	categories, err := client.Categories()
	if err != nil {
		return 0, fmt.Errorf("listing categories: %w", err)
	}
	var options []huh.Option[int64]
	for _, c := range categories {
		options = append(options, option(c.Title, c.ID))
	}
	return pick("Category", options)
}

func pickFeed(keep func(*miniflux.Feed) bool) (int64, error) {
	feeds, err := client.Feeds()
	if err != nil {
		return 0, fmt.Errorf("listing feeds: %w", err)
	}
	var options []huh.Option[int64]
	for _, f := range feeds {
		if keep(f) {
			options = append(options, option(f.Title, f.ID))
		}
	}
	return pick("Feed", options)
}

func option(title string, id int64) huh.Option[int64] {
	return huh.NewOption(fmt.Sprintf("%s (%v)", title, id), id)
}
