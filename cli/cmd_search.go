package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tamnd/leanpub-cli/leanpub"
)

// bookRow is the display-only struct for table output with formatted prices.
type bookRow struct {
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	Authors    string `json:"authors"`
	MinPrice   string `json:"min_price"`
	SugPrice   string `json:"sug_price"`
	Rating     string `json:"rating"`
	NumRatings int    `json:"num_ratings"`
	Pages      int    `json:"pages"`
	Copies     int    `json:"copies"`
	URL        string `json:"url"`
}

func toBookRow(b leanpub.Book) bookRow {
	return bookRow{
		Slug:       b.Slug,
		Title:      b.Title,
		Authors:    b.Authors,
		MinPrice:   fmt.Sprintf("$%.2f", b.MinPrice),
		SugPrice:   fmt.Sprintf("$%.2f", b.SugPrice),
		Rating:     fmt.Sprintf("%.1f", b.Rating),
		NumRatings: b.NumRatings,
		Pages:      b.PageCount,
		Copies:     b.Copies,
		URL:        b.URL,
	}
}

func toBookRows(books []leanpub.Book) []bookRow {
	rows := make([]bookRow, len(books))
	for i, b := range books {
		rows[i] = toBookRow(b)
	}
	return rows
}

func (a *App) renderBooks(books []leanpub.Book) error {
	if Format(a.output) == FormatTable && a.template == "" {
		return a.render(toBookRows(books))
	}
	return a.render(books)
}

func (a *App) searchCmd() *cobra.Command {
	var category string
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search books on Leanpub",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(20)
			a.progressf("searching for %q...", args[0])
			books, err := a.client.Search(cmd.Context(), args[0], category, n)
			if err != nil {
				return mapFetchErr(err)
			}
			if err := a.renderBooks(books); err != nil {
				return err
			}
			if len(books) == 0 {
				return codeError(exitNoData, nil)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&category, "category", "", "filter by category ID (see: leanpub categories)")
	return cmd
}

func (a *App) topCmd() *cobra.Command {
	var category string
	cmd := &cobra.Command{
		Use:   "top",
		Short: "Browse featured/recent books on Leanpub",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching top books...")
			books, err := a.client.Top(cmd.Context(), category, n)
			if err != nil {
				return mapFetchErr(err)
			}
			if err := a.renderBooks(books); err != nil {
				return err
			}
			if len(books) == 0 {
				return codeError(exitNoData, nil)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&category, "category", "", "filter by category ID (see: leanpub categories)")
	return cmd
}
