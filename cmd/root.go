package cmd

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/Jesseman-418/jobhunt/internal/db"
)

var (
	dbPath string
	conn   *sql.DB
)

var rootCmd = &cobra.Command{
	Use:   "jobhunt",
	Short: "A CLI job application tracker",
	Long: `jobhunt is a command-line tool for tracking job applications
through every stage of the hiring pipeline — from saved to offer.

Track companies, positions, statuses, salaries, and notes.
View statistics, filter your pipeline, and export to CSV.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip database initialization for help and completion commands.
		if cmd.Name() == "help" || cmd.Name() == "completion" {
			return nil
		}

		path := dbPath
		if path == "" {
			var err error
			path, err = db.DefaultDBPath()
			if err != nil {
				return fmt.Errorf("resolving database path: %w", err)
			}
		}

		var err error
		conn, err = db.Open(path)
		if err != nil {
			return fmt.Errorf("opening database: %w", err)
		}
		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if conn != nil {
			conn.Close()
		}
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dbPath, "db", "", "path to SQLite database (default: ~/.jobhunt/jobhunt.db)")
}

// Execute runs the root command.
func Execute() error {
	if err := rootCmd.Execute(); err != nil {
		// Cobra already prints the error; avoid double-printing.
		os.Exit(1)
	}
	return nil
}
