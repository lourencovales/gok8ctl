package output

import (
	"bytes"
	"testing"
)

func TestColorWriter_NoColor(t *testing.T) {
	var buf bytes.Buffer
	w := &ColorWriter{out: &buf, useColor: false}

	got := w.Colored(Red, "error")
	if got != "error" {
		t.Errorf("Colored() = %q; want %q", got, "error")
	}
}

func TestColorWriter_WithColor(t *testing.T) {
	var buf bytes.Buffer
	w := &ColorWriter{out: &buf, useColor: true}

	got := w.Colored(Red, "error")
	want := Red + "error" + Reset
	if got != want {
		t.Errorf("Colored() = %q; want %q", got, want)
	}
}

func TestColorWriter_Write(t *testing.T) {
	var buf bytes.Buffer
	w := &ColorWriter{out: &buf, useColor: false}

	n, err := w.Write([]byte("test"))
	if err != nil || n != 4 {
		t.Errorf("Write() = %d, %v; want 4, nil", n, err)
	}
	if buf.String() != "test" {
		t.Errorf("buffer = %q; want %q", buf.String(), "test")
	}
}

func TestColorWriter_Printf(t *testing.T) {
	var buf bytes.Buffer
	w := &ColorWriter{out: &buf, useColor: false}

	w.Printf("", "count: %d", 42)
	if buf.String() != "count: 42" {
		t.Errorf("Printf output = %q; want %q", buf.String(), "count: 42")
	}
}

func TestColorWriter_Println(t *testing.T) {
	var buf bytes.Buffer
	w := &ColorWriter{out: &buf, useColor: false}

	w.Println("", "hello")
	if buf.String() != "hello\n" {
		t.Errorf("Println output = %q; want %q", buf.String(), "hello\n")
	}
}

func TestColorWriter_StatusIcon(t *testing.T) {
	var buf bytes.Buffer

	w := &ColorWriter{out: &buf, useColor: false}
	if got := w.StatusIcon(true); got != "✓" {
		t.Errorf("StatusIcon(true) = %q; want ✓", got)
	}
	if got := w.StatusIcon(false); got != "x" {
		t.Errorf("StatusIcon(false) = %q; want x", got)
	}

	w.useColor = true
	if got := w.StatusIcon(true); got != Green+"✓"+Reset {
		t.Errorf("StatusIcon(true) colored = %q", got)
	}
}

func TestColorFor(t *testing.T) {
	if got := ColorFor(0); got != Cyan {
		t.Errorf("ColorFor(0) = %q; want Cyan", got)
	}
	if got := ColorFor(1); got != Yellow {
		t.Errorf("ColorFor(1) = %q; want Yellow", got)
	}

	// test wrap around
	if got := ColorFor(len(Colors)); got != Colors[0] {
		t.Errorf("ColorFor(%d) should wrap to first color", len(Colors))
	}
}
