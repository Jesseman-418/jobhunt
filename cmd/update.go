package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/Jesseman-418/jobhunt/internal/db"
	"github.com/Jesseman-418/jobhunt/internal/models"
	"github.com/Jesseman-418/jobhunt/internal/ui"
)

var (
	updateStatus  string
	updateCompany string
	updateURL     string
	updateSalary  string
	updateNotes   string
)

var updateCmd = &cobra.Command{
	Use:   "update [id]",
	Short: "Update a job application",
	Long: `Update fields on an existing job application by ID.

At least one flag must be provided. Use --status to change the
application status, or update other fields like company, URL,
salary, and notes.`,
	Example: `  jobhunt update 1 --status interview
  jobhunt update 3 --salary "180k" --notes "Second round scheduled"
  jobhunt update 5 --status offer --salary "200k"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid ID %q: must be a number", args[0])
		}

		fields := make(map[string]string)

		if cmd.Flags().Changed("status") {
			status, err := models.ParseStatus(updateStatus)
			if err != nil {
				return err
			}
			fields["status"] = string(status)
		}
		if cmd.Flags().Changed("company") {
			fields["company"] = updateCompany
		}
		if cmd.Flags().Changed("url") {
			fields["url"] = updateURL
		}
		if cmd.Flags().Changed("salary") {
			fields["salary"] = updateSalary
		}
		if cmd.Flags().Changed("notes") {
			fields["notes"] = updateNotes
		}

		if len(fields) == 0 {
			return fmt.Errorf("no fields to update; use --status, --company, --url, --salary, or --notes")
		}

		store := db.NewStore(conn)
		if err := store.UpdateFields(id, fields); err != nil {
			return err
		}

		job, err := store.GetJob(id)
		if err != nil {
			return err
		}

		fmt.Println(ui.Success.Render(fmt.Sprintf("Updated job #%d: %s at %s [%s]",
			job.ID, job.Position, job.Company, job.Status)))

		return nil
	},
}

func init() {
	updateCmd.Flags().StringVarP(&updateStatus, "status", "s", "", "new status")
	updateCmd.Flags().StringVarP(&updateCompany, "company", "c", "", "new company name")
	updateCmd.Flags().StringVarP(&updateURL, "url", "u", "", "new URL")
	updateCmd.Flags().StringVar(&updateSalary, "salary", "", "new salary")
	updateCmd.Flags().StringVarP(&updateNotes, "notes", "n", "", "new notes")

	rootCmd.AddCommand(updateCmd)
}
