package output

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"
)

type Table struct {
	w       *tabwriter.Writer
	headers []string
}

// NewTable creates a new table writer.
func NewTable(out io.Writer, headers ...string) *Table {
	if out == nil {
		out = os.Stdout
	}

	t := &Table{
		w:       tabwriter.NewWriter(out, 0, 0, 2, ' ', 0),
		headers: headers,
	}

	if len(headers) > 0 {
		t.writeRow(headers)
	}

	return t
}

// writeRows is a helper for writing rows to the table
func (t *Table) writeRow(cols []string) {
	fmt.Fprintln(t.w, strings.Join(cols, "\t"))
}

// AddRow adds a row to the table
func (t *Table) AddRow(cols ...string) {
	t.writeRow(cols)
}

// Render flushes the table output
func (t *Table) Render() error {
	return t.w.Flush()
}

// FormatDuration formats a duration in a human-readable format
func FormatDuration(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

// FormatAge formats the age since a given time
func FormatAge(t time.Time) string {
	return FormatDuration(time.Since(t))
}
