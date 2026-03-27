package cmd

import (
	"github.com/spf13/cobra"

	"github.com/Jesseman-418/jobhunt/internal/db"
	"github.com/Jesseman-418/jobhunt/internal/ui"
)

var (
	listStatus  string
	listCompany string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List job applications",
	Long: `List all job applications, optionally filtered by status or company.

Results are sorted by most recently updated.`,
	Example: `  jobhunt list
  jobhunt list --status interview
  jobhunt list --company google
  jobhunt list --status applied --company stripe`,
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		store := db.NewStore(conn)
		jobs, err := store.ListJobs(db.ListFilter{
			Status:  listStatus,
			Company: listCompany,
		})
		if err != nil {
			return err
		}

		ui.RenderJobTable(jobs)
		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&listStatus, "status", "s", "", "filter by status")
	listCmd.Flags().StringVarP(&listCompany, "company", "c", "", "filter by company name (partial match)")

	rootCmd.AddCommand(listCmd)
}
