package output

import (
	"bytes"
	"testing"
	"time"
)

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "0s"},
		{30 * time.Second, "30s"},
		{59 * time.Second, "59s"},
		{time.Minute, "1m"},
		{5 * time.Minute, "5m"},
		{59 * time.Minute, "59m"},
		{time.Hour, "1h"},
		{3 * time.Hour, "3h"},
		{23 * time.Hour, "23h"},
		{24 * time.Hour, "1d"},
		{48 * time.Hour, "2d"},
		{72 * time.Hour, "3d"},
	}

	for _, tt := range tests {
		got := FormatDuration(tt.d)
		if got != tt.want {
			t.Errorf("FormatDuration(%v) = %q; want %q", tt.d, got, tt.want)
		}
	}
}

func TestNewTable(t *testing.T) {
	var buf bytes.Buffer
	tbl := NewTable(&buf, "NAME", "STATUS")

	if tbl == nil {
		t.Fatal("NewTable returned nil")
	}
	if len(tbl.headers) != 2 {
		t.Errorf("headers = %d; want 2", len(tbl.headers))
	}
}

func TestNewTable_NilWriter(t *testing.T) {
	tbl := NewTable(nil, "COL")

	if tbl == nil {
		t.Fatal("NewTable with nil writer returned nil")
	}
}

func TestTable_AddRow(t *testing.T) {
	var buf bytes.Buffer
	tbl := NewTable(&buf)

	tbl.AddRow("a", "b", "c")
	tbl.Render()

	// just verify no panic and something was written
	if buf.Len() == 0 {
		t.Error("expected output after AddRow")
	}
}
