package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) bookCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "book <slug>",
		Short: "Show details for a single book by slug",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a.progressf("fetching book %q...", args[0])
			book, err := a.client.GetBook(cmd.Context(), args[0])
			if err != nil {
				return mapFetchErr(err)
			}
			if Format(a.output) == FormatTable && a.template == "" {
				return a.render(toBookRow(book))
			}
			return a.render(book)
		},
	}
}
