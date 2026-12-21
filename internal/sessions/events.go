package sessions

const (
	EventState      = "session:state"
	EventOutput     = "session:output"
	EventError      = "session:error"
	EventExit       = "session:exit"
	EventHostKey    = "session:hostkey"
	EventCredential = "session:credential"
)

type StateEvent struct {
	SessionID string `json:"sessionId"`
	State     string `json:"state"`
	Message   string `json:"message,omitempty"`
}

type OutputEvent struct {
	SessionID string `json:"sessionId"`
	Data      string `json:"data"`
}

type ErrorEvent struct {
	SessionID string `json:"sessionId"`
	Code      string `json:"code"`
	Message   string `json:"message"`
}