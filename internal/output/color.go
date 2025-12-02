package output

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// ANSI color codes
const (
	Reset   = "\033[0m"
	Bold    = "\033[1m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
)

type ColorWriter struct {
	out      io.Writer
	useColor bool
}

// NewColorWriter creates a new ColorWriter. Color is enabled if the output is a
// terminal and NO_COLOR is not set
func NewColorWriter(out io.Writer) *ColorWriter {
	useColor := false
	if f, ok := out.(*os.File); ok {
		useColor = term.IsTerminal(int(f.Fd())) && os.Getenv("NO_COLOR") == ""
	}
	return &ColorWriter{out: out, useColor: useColor}
}

// Write implements io.Writer
func (w *ColorWriter) Write(p []byte) (n int, err error) {
	return w.out.Write(p)
}

// Colored returns a string wrapped in the given color code
func (w *ColorWriter) Colored(color, text string) string {
	if !w.useColor {
		return text
	}
	return color + text + Reset
}

// Printf prints formatted output with optional color
func (w *ColorWriter) Printf(color, format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	fmt.Fprint(w.out, w.Colored(color, text))
}

// Println prints a line with optional color
func (w *ColorWriter) Println(color, text string) {
	fmt.Fprintln(w.out, w.Colored(color, text))
}

// StatusIcon returns a colored status icon
func (w *ColorWriter) StatusIcon(ok bool) string {
	if ok {
		return w.Colored(Green, "✓")
	}
	return w.Colored(Red, "x")
}

// Colors is a palette for differentiating multiple items
var Colors = []string{Cyan, Yellow, Green, Magenta, Blue, Red, White}

// ColorFor returns a color from the palette
func ColorFor(index int) string {
	return Colors[index%len(Colors)]
}
