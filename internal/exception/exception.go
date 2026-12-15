// Package exception defines structured errors shared by index operations and the REST API.
package exception

// Kind is both an errors.Is target and the Elasticsearch error type.
type Kind string

func (k Kind) Error() string { return string(k) }

type Exception struct {
	Kind     Kind
	Reason   string
	Status   int
	Metadata map[string]any
	Cause    error
}

func (e *Exception) Error() string        { return e.Reason }
func (e *Exception) Is(target error) bool { return e.Kind == target }
func (e *Exception) Unwrap() error        { return e.Cause }
