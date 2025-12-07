package errors

import (
	"errors"
	"testing"
)

func TestResourceError_Error(t *testing.T) {
	err := &ResourceError{Kind: "pod", Name: "nginx", Err: ErrNotFound}

	want := `pod "nginx": not found`
	if got := err.Error(); got != want {
		t.Errorf("Error() = %q; want %q", got, want)
	}
}

func TestResourceError_Unwrap(t *testing.T) {
	err := &ResourceError{Kind: "pod", Name: "nginx", Err: ErrNotFound}

	if !errors.Is(err, ErrNotFound) {
		t.Error("Unwrap failed: errors.Is returned false")
	}
}

func TestNewResourceError(t *testing.T) {
	err := NewResourceError("deployment", "app", ErrTimeout)

	var re *ResourceError
	if !errors.As(err, &re) {
		t.Fatal("NewResourceError did not return *ResourceError")
	}
	if re.Kind != "deployment" || re.Name != "app" {
		t.Errorf("got Kind=%q Name=%q; want deployment, app", re.Kind, re.Name)
	}
}

func TestNotFound(t *testing.T) {
	err := NotFound("service", "api")

	if !errors.Is(err, ErrNotFound) {
		t.Error("NotFound() should wrap ErrNotFound")
	}

	var re *ResourceError
	if !errors.As(err, &re) {
		t.Fatal("NotFound did not return *ResourceError")
	}
	if re.Kind != "service" || re.Name != "api" {
		t.Errorf("got Kind=%q Name=%q; want service, api", re.Kind, re.Name)
	}
}

func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"ErrNotFound", ErrNotFound, true},
		{"wrapped", NotFound("pod", "x"), true},
		{"other", ErrTimeout, false},
	}

	for _, tt := range tests {
		if got := IsNotFound(tt.err); got != tt.want {
			t.Errorf("IsNotFound(%s) = %v; want %v", tt.name, got, tt.want)
		}
	}
}

func TestWrap(t *testing.T) {
	err := Wrap(ErrTimeout, "fetching data")

	if err == nil {
		t.Fatal("Wrap returned nil")
	}
	if !errors.Is(err, ErrTimeout) {
		t.Error("wrapped error should contain original")
	}
	if got := err.Error(); got != "fetching data: timeout" {
		t.Errorf("Error() = %q; want %q", got, "fetching data: timeout")
	}
}

func TestWrap_Nil(t *testing.T) {
	if err := Wrap(nil, "msg"); err != nil {
		t.Errorf("Wrap(nil) = %v; want nil", err)
	}
}

func TestSentinelErrors(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{ErrNotFound, "not found"},
		{ErrUnauthorized, "unauthorized"},
		{ErrForbidden, "forbidden"},
		{ErrTimeout, "timeout"},
		{ErrInvalidInput, "invalid input"},
	}

	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("%v.Error() = %q; want %q", tt.err, got, tt.want)
		}
	}
}
