package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) categoriesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "categories",
		Short: "List available Leanpub category IDs",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cats := a.client.Categories()
			return a.renderOrEmpty(cats, len(cats))
		},
	}
}
