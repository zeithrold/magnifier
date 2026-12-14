package exception

import (
	"errors"
	"fmt"
	"testing"
)

func TestWrappedException(t *testing.T) {
	const kind Kind = "example_exception"
	cause := errors.New("underlying failure")
	ex := &Exception{Kind: kind, Reason: "invalid input", Status: 400, Cause: cause}
	err := fmt.Errorf("request failed: %w", ex)

	if !errors.Is(err, kind) || errors.Is(err, Kind("other_exception")) {
		t.Fatal("incorrect exception kind match")
	}
	if !errors.Is(err, cause) {
		t.Fatal("lost underlying cause")
	}
	var got *Exception
	if !errors.As(err, &got) || got != ex || got.Error() != "invalid input" {
		t.Fatalf("unexpected exception: %+v", got)
	}
}
