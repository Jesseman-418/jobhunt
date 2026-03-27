package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/Jesseman-418/jobhunt/internal/db"
	"github.com/Jesseman-418/jobhunt/internal/ui"
)

var deleteForce bool

var deleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a job application",
	Long:  `Permanently delete a job application by ID.`,
	Example: `  jobhunt delete 3
  jobhunt delete 3 --force`,
	Aliases: []string{"rm"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid ID %q: must be a number", args[0])
		}

		store := db.NewStore(conn)

		// Show what will be deleted.
		job, err := store.GetJob(id)
		if err != nil {
			return err
		}

		if !deleteForce {
			fmt.Printf("Delete %s at %s [%s]? This cannot be undone.\n",
				ui.Highlight.Render(job.Position),
				ui.Highlight.Render(job.Company),
				ui.StyledStatus(job.Status),
			)
			fmt.Print("Use --force to confirm: ")
			fmt.Println(ui.Muted.Render("jobhunt delete " + args[0] + " --force"))
			return nil
		}

		if err := store.DeleteJob(id); err != nil {
			return err
		}

		fmt.Println(ui.Success.Render(fmt.Sprintf("Deleted job #%d: %s at %s",
			job.ID, job.Position, job.Company)))

		return nil
	},
}

func init() {
	deleteCmd.Flags().BoolVarP(&deleteForce, "force", "f", false, "skip confirmation")

	rootCmd.AddCommand(deleteCmd)
}
