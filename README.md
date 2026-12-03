# jobhunt

[Project page and CLI walkthrough](https://jobhunt-self-one.vercel.app/) · [CI build and smoke test runs](https://github.com/Jesseman-418/jobhunt/actions)

A fast, local-first CLI job application tracker built in Go.

Track every application from saved to offer, view pipeline statistics, filter by status or company, and export to CSV -- all from your terminal.

## Features

- **Add** applications with company, position, URL, salary, and notes
- **List** with filters by status and company (partial match)
- **Update** status and fields on any application
- **Delete** with confirmation safety
- **Stats** dashboard with colored status bars, response rate, and timing metrics
- **Export** your full pipeline to CSV
- Pure Go SQLite (no CGO required) -- single binary, zero dependencies at runtime
- Data stored locally at `~/.jobhunt/jobhunt.db`

## Installation

### From source

```bash
git clone https://github.com/Jesseman-418/jobhunt.git
cd jobhunt
make build
```

The binary will be at `./bin/jobhunt`. Move it to your PATH:

```bash
mv ./bin/jobhunt /usr/local/bin/
```

Or install directly:

```bash
go install github.com/Jesseman-418/jobhunt@latest
```

## Usage

### Add an application

```bash
jobhunt add "Software Engineer" --company "Google" --url "https://careers.google.com/123" --salary "150k"
jobhunt add "Backend Developer" --company "Stripe" --status applied --notes "Referral from Jane"
```

### List applications

```bash
jobhunt list                        # All applications
jobhunt list --status interview     # Filter by status
jobhunt list --company google       # Filter by company (partial match)
jobhunt list -s applied -c meta     # Combine filters
```

### Update an application

```bash
jobhunt update 1 --status interview
jobhunt update 3 --salary "180k" --notes "Second round next Tuesday"
jobhunt update 5 --status offer --salary "200k"
```

### Delete an application

```bash
jobhunt delete 3           # Shows confirmation prompt
jobhunt delete 3 --force   # Skip confirmation
```

### View statistics

```bash
jobhunt stats
```

Displays:
- Total applications, this week, this month
- Response rate (% that moved past "applied")
- Average response time in days
- Colored bar chart breakdown by status

### Export to CSV

```bash
jobhunt export jobs.csv
jobhunt export ~/Desktop/applications.csv
```

## Valid Statuses

| Status      | Description                      |
|-------------|----------------------------------|
| `saved`     | Bookmarked, not yet applied      |
| `applied`   | Application submitted            |
| `screening` | Recruiter screen / phone screen  |
| `interview` | Technical or onsite interview    |
| `offer`     | Received an offer                |
| `rejected`  | Application rejected             |
| `withdrawn` | You withdrew your application    |

## Custom Database Path

By default, data is stored at `~/.jobhunt/jobhunt.db`. Override with:

```bash
jobhunt --db /path/to/custom.db list
```

## Project Structure

```
jobhunt/
├── cmd/                    # CLI commands (cobra)
│   ├── root.go             # Root command and DB lifecycle
│   ├── add.go              # Add a job application
│   ├── list.go             # List with filters
│   ├── update.go           # Update fields by ID
│   ├── delete.go           # Delete with confirmation
│   ├── stats.go            # Statistics dashboard
│   └── export.go           # CSV export
├── internal/
│   ├── db/
│   │   ├── db.go           # Database connection and init
│   │   ├── migrations.go   # Schema versioning
│   │   └── queries.go      # All SQL operations
│   ├── models/
│   │   └── job.go          # Domain types and validation
│   └── ui/
│       ├── table.go        # Table and dashboard rendering
│       └── style.go        # Terminal styling (lipgloss)
├── main.go                 # Entry point
├── go.mod
├── Makefile
└── .gitignore
```

## Tech Stack

- [Go](https://go.dev/) 1.23+
- [cobra](https://github.com/spf13/cobra) -- CLI framework
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) -- Pure Go SQLite driver
- [lipgloss](https://github.com/charmbracelet/lipgloss) -- Terminal styling
- [tablewriter](https://github.com/olekukonko/tablewriter) -- ASCII table output

## Screenshots

<!-- Add terminal screenshots here -->

## License

MIT
