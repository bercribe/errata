package cmd

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/spf13/cobra"
	miniflux "miniflux.app/v2/client"
)

var pointsRe = regexp.MustCompile(`\n<p>Points: (\d+)</p>\n`)

type article struct {
	id        int64
	published time.Time
	points    int
}

func init() {
	var (
		feedID              int64
		days, perWeek, bins int
		plot, cull          bool
	)

	c := &cobra.Command{
		Use:   "hn",
		Short: "Cull low-scoring Hacker News articles",
		RunE: func(cmd *cobra.Command, args []string) error {
			if days < 1 || perWeek < 1 || bins < 1 {
				return fmt.Errorf("articles, days, and bins must be positive")
			}
			if !cmd.Flags().Changed("feed-id") {
				var err error
				if feedID, err = pickFeed(func(f *miniflux.Feed) bool {
					u, err := url.Parse(f.FeedURL)
					return err == nil && u.Hostname() == "hnrss.org"
				}); err != nil {
					return err
				}
			}

			articles, err := hnArticles(feedID, days)
			if err != nil {
				return err
			}
			if len(articles) == 0 {
				fmt.Println("no articles found")
				return nil
			}

			threshold := pointThreshold(articles, days*perWeek/7)
			var low []article
			for _, a := range articles {
				if a.points < threshold {
					low = append(low, a)
				}
			}

			if plot {
				if err := plotArticles(articles, low, bins); err != nil {
					return fmt.Errorf("plotting: %w", err)
				}
			}

			fmt.Printf("Will cull %d out of %d articles below %d points\n",
				len(low), len(articles), threshold)

			if !cull || len(low) == 0 {
				return nil
			}
			ids := make([]int64, len(low))
			for i, a := range low {
				ids[i] = a.id
			}
			if err := client.UpdateEntries(ids, miniflux.EntryStatusRead); err != nil {
				return fmt.Errorf("culling: %w", err)
			}
			fmt.Println("Done")
			return nil
		},
	}

	f := c.Flags()
	f.Int64VarP(&feedID, "feed-id", "f", 0, "feed ID")
	f.IntVarP(&days, "days", "d", 28, "days to look back")
	f.IntVarP(&perWeek, "articles", "a", 7, "articles per week")
	f.IntVarP(&bins, "bins", "b", 100, "histogram bins")
	f.BoolVarP(&plot, "plot-histograms", "p", false, "show histograms")
	f.BoolVarP(&cull, "cull-articles", "c", false, "mark low articles read")
	root.AddCommand(c)
}

func hnArticles(feedID int64, days int) ([]article, error) {
	const limit = 1000

	res, err := client.FeedEntries(feedID, &miniflux.Filter{
		PublishedAfter: time.Now().AddDate(0, 0, -days).Unix(),
		Limit:          limit,
	})
	if err != nil {
		return nil, fmt.Errorf("listing entries: %w", err)
	}
	if len(res.Entries) == limit {
		slog.Warn("hit article limit", "limit", limit)
	}

	var articles []article
	for _, e := range res.Entries {
		m := pointsRe.FindStringSubmatch(e.Content)
		if m == nil {
			slog.Warn("no points found", "id", e.ID)
			continue
		}
		points, err := strconv.Atoi(m[1])
		if err != nil {
			return nil, err
		}
		articles = append(articles, article{e.ID, e.Date, points})
	}
	return articles, nil
}

func pointThreshold(articles []article, target int) int {
	points := make([]int, len(articles))
	for i, a := range articles {
		points[i] = a.points
	}
	slices.Sort(points)

	if target <= 0 || target > len(points) {
		return points[0]
	}
	return points[len(points)-target]
}

func histogram(title string, values []float64, bins int, label func(float64) string) *charts.Bar {
	var labels []string
	var data []opts.BarData

	if len(values) > 0 {
		lo, hi := slices.Min(values), slices.Max(values)
		width := (hi - lo) / float64(bins)
		if width == 0 {
			width = 1
		}
		counts := make([]int, bins)
		for _, v := range values {
			counts[min(int((v-lo)/width), bins-1)]++
		}
		for i, n := range counts {
			labels = append(labels, label(lo+float64(i)*width))
			data = append(data, opts.BarData{Value: n})
		}
	}

	bar := charts.NewBar()
	bar.SetGlobalOptions(charts.WithTitleOpts(opts.Title{Title: title}))
	bar.SetXAxis(labels).AddSeries("articles", data)
	return bar
}

func plotArticles(all, low []article, bins int) error {
	var points, dates []float64
	for _, a := range all {
		points = append(points, float64(a.points))
	}
	for _, a := range low {
		dates = append(dates, float64(a.published.Unix()))
	}

	page := components.NewPage()
	page.AddCharts(
		histogram("Points", points, bins, func(v float64) string {
			return strconv.Itoa(int(v))
		}),
		histogram("Culled by date", dates, bins, func(v float64) string {
			return time.Unix(int64(v), 0).Format(time.DateOnly)
		}),
	)

	file, err := os.CreateTemp("", "hn-*.html")
	if err != nil {
		return err
	}
	defer file.Close()

	if err := page.Render(file); err != nil {
		return err
	}
	fmt.Println("plot written to", file.Name())
	return exec.Command("xdg-open", file.Name()).Start()
}
