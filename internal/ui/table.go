package ui

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/olekukonko/tablewriter"

	"github.com/Jesseman-418/jobhunt/internal/models"
)

// RenderJobTable outputs a formatted table of job applications to stdout.
func RenderJobTable(jobs []models.JobApplication) {
	RenderJobTableTo(os.Stdout, jobs)
}

// RenderJobTableTo outputs a formatted table of job applications to the given writer.
func RenderJobTableTo(w io.Writer, jobs []models.JobApplication) {
	if len(jobs) == 0 {
		fmt.Fprintln(w, Muted.Render("No applications found."))
		return
	}

	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"ID", "Company", "Position", "Status", "Salary", "Applied", "Updated"})
	table.SetBorder(false)
	table.SetColumnSeparator("  ")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetHeaderLine(true)
	table.SetTablePadding("  ")

	for _, j := range jobs {
		table.Append([]string{
			fmt.Sprintf("%d", j.ID),
			j.Company,
			truncate(j.Position, 30),
			StyledStatus(j.Status),
			j.Salary,
			j.AppliedAt.Format("2006-01-02"),
			j.UpdatedAt.Format("2006-01-02"),
		})
	}

	table.Render()
}

// RenderStatsBoard displays the statistics dashboard.
func RenderStatsBoard(stats *models.Stats) {
	fmt.Println(Title.Render("Job Hunt Statistics"))
	fmt.Println()

	// Summary row
	fmt.Printf("  %s %s    %s %s    %s %s\n",
		Highlight.Render("Total:"), fmt.Sprintf("%d", stats.Total),
		Highlight.Render("This Week:"), fmt.Sprintf("%d", stats.ThisWeek),
		Highlight.Render("This Month:"), fmt.Sprintf("%d", stats.ThisMonth),
	)
	fmt.Println()

	// Response metrics
	fmt.Printf("  %s %.1f%%    %s",
		Highlight.Render("Response Rate:"), stats.ResponseRate,
		Highlight.Render("Avg Response Time: "),
	)
	if stats.AvgResponseDays > 0 {
		fmt.Printf("%.1f days\n", stats.AvgResponseDays)
	} else {
		fmt.Println(Muted.Render("N/A"))
	}
	fmt.Println()

	// Status breakdown with bar chart
	fmt.Println(Subtitle.Render("  Status Breakdown"))
	fmt.Println()

	maxCount := 0
	for _, sc := range stats.ByStatus {
		if sc.Count > maxCount {
			maxCount = sc.Count
		}
	}

	barWidth := 30
	for _, sc := range stats.ByStatus {
		label := fmt.Sprintf("  %-11s", sc.Status)
		styledLabel := lipgloss.NewStyle().
			Foreground(StatusColor(sc.Status)).
			Bold(true).
			Render(label)

		filled := 0
		if maxCount > 0 {
			filled = (sc.Count * barWidth) / maxCount
		}
		if filled == 0 && sc.Count > 0 {
			filled = 1
		}

		bar := lipgloss.NewStyle().
			Foreground(StatusColor(sc.Status)).
			Render(strings.Repeat("█", filled))
		empty := strings.Repeat("░", barWidth-filled)
		count := fmt.Sprintf(" %d", sc.Count)

		fmt.Printf("%s %s%s%s\n", styledLabel, bar, Muted.Render(empty), count)
	}
	fmt.Println()
}

// truncate shortens a string to the given length, appending "..." if truncated.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
