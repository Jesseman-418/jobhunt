package cmd

import (
	"github.com/spf13/cobra"

	"github.com/Jesseman-418/jobhunt/internal/db"
	"github.com/Jesseman-418/jobhunt/internal/ui"
)

var statsCmd = &cobra.Command{
	Use:     "stats",
	Short:   "Show application statistics",
	Long:    `Display a dashboard with application counts, status breakdown, response rate, and timing metrics.`,
	Example: `  jobhunt stats`,
	RunE: func(cmd *cobra.Command, args []string) error {
		store := db.NewStore(conn)
		stats, err := store.GetStats()
		if err != nil {
			return err
		}

		ui.RenderStatsBoard(stats)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}
