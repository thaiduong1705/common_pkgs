package response

// Message is the common part of every response body, success or error.
type Message struct {
	Message string `json:"message,omitempty"`
}

// NewMessage builds a Message.
func NewMessage(message string) Message {
	return Message{Message: message}
}
