package apperror

// Kind describes a domain error without depending on HTTP.
type Kind int

const (
	Invalid Kind = iota + 1
	NotFound
	Conflict
)

// Error contains a message that is safe to return to a client.
type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string { return e.Message }

func New(kind Kind, message string) *Error {
	return &Error{Kind: kind, Message: message}
}
