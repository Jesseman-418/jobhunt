package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Jesseman-418/jobhunt/internal/db"
	"github.com/Jesseman-418/jobhunt/internal/models"
	"github.com/Jesseman-418/jobhunt/internal/ui"
)

var (
	addCompany string
	addURL     string
	addStatus  string
	addSalary  string
	addNotes   string
)

var addCmd = &cobra.Command{
	Use:   "add [position]",
	Short: "Add a new job application",
	Long: `Add a new job application to the tracker.

The position title is required as the first argument.
Use flags to set company, URL, salary, status, and notes.`,
	Example: `  jobhunt add "Software Engineer" --company "Google" --url "https://careers.google.com/123" --salary "150k"
  jobhunt add "Backend Developer" --company "Stripe" --status applied --notes "Referral from Jane"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		position := args[0]

		status := models.StatusSaved
		if addStatus != "" {
			var err error
			status, err = models.ParseStatus(addStatus)
			if err != nil {
				return err
			}
		}

		store := db.NewStore(conn)
		job, err := store.InsertJob(&models.JobApplication{
			Company:  addCompany,
			Position: position,
			URL:      addURL,
			Status:   status,
			Salary:   addSalary,
			Notes:    addNotes,
		})
		if err != nil {
			return fmt.Errorf("adding job: %w", err)
		}

		fmt.Println(ui.Success.Render(fmt.Sprintf("Added job #%d: %s at %s [%s]",
			job.ID, job.Position, job.Company, job.Status)))

		return nil
	},
}

func init() {
	addCmd.Flags().StringVarP(&addCompany, "company", "c", "", "company name (required)")
	addCmd.Flags().StringVarP(&addURL, "url", "u", "", "job posting URL")
	addCmd.Flags().StringVarP(&addStatus, "status", "s", "", "initial status (default: saved)")
	addCmd.Flags().StringVar(&addSalary, "salary", "", "salary or compensation")
	addCmd.Flags().StringVarP(&addNotes, "notes", "n", "", "additional notes")
	_ = addCmd.MarkFlagRequired("company")

	rootCmd.AddCommand(addCmd)
}
