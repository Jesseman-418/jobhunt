package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/Jesseman-418/jobhunt/internal/db"
	"github.com/Jesseman-418/jobhunt/internal/ui"
)

var exportCmd = &cobra.Command{
	Use:   "export [filename]",
	Short: "Export applications to CSV",
	Long: `Export all job applications to a CSV file.

The output file path is required as the first argument.
All fields are included: ID, Company, Position, URL, Status,
Salary, Notes, Applied date, and Updated date.`,
	Example: `  jobhunt export jobs.csv
  jobhunt export ~/Desktop/applications.csv`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filename := args[0]

		store := db.NewStore(conn)
		jobs, err := store.ListJobs(db.ListFilter{})
		if err != nil {
			return fmt.Errorf("fetching jobs: %w", err)
		}

		if len(jobs) == 0 {
			fmt.Println(ui.Muted.Render("No applications to export."))
			return nil
		}

		file, err := os.Create(filename)
		if err != nil {
			return fmt.Errorf("creating file %s: %w", filename, err)
		}
		defer file.Close()

		writer := csv.NewWriter(file)
		defer writer.Flush()

		// Write header.
		header := []string{"ID", "Company", "Position", "URL", "Status", "Salary", "Notes", "Applied", "Updated"}
		if err := writer.Write(header); err != nil {
			return fmt.Errorf("writing CSV header: %w", err)
		}

		// Write rows.
		for _, j := range jobs {
			row := []string{
				strconv.FormatInt(j.ID, 10),
				j.Company,
				j.Position,
				j.URL,
				string(j.Status),
				j.Salary,
				j.Notes,
				j.AppliedAt.Format("2006-01-02 15:04:05"),
				j.UpdatedAt.Format("2006-01-02 15:04:05"),
			}
			if err := writer.Write(row); err != nil {
				return fmt.Errorf("writing CSV row: %w", err)
			}
		}

		fmt.Println(ui.Success.Render(fmt.Sprintf("Exported %d applications to %s", len(jobs), filename)))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(exportCmd)
}
