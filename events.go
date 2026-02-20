package codexsdk

// EventType represents the type of a thread event.
type EventType string

const (
	EventThreadStarted EventType = "thread.started"
	EventTurnStarted   EventType = "turn.started"
	EventTurnCompleted EventType = "turn.completed"
	EventTurnFailed    EventType = "turn.failed"
	EventItemStarted   EventType = "item.started"
	EventItemUpdated   EventType = "item.updated"
	EventItemCompleted EventType = "item.completed"
	EventError         EventType = "error"
)

// Usage describes the token usage during a turn.
type Usage struct {
	InputTokens       int `json:"input_tokens"`
	CachedInputTokens int `json:"cached_input_tokens"`
	OutputTokens      int `json:"output_tokens"`
}

// ThreadError represents a fatal error reported by the agent.
type ThreadError struct {
	Message string `json:"message"`
}

// ThreadEvent is a flat struct representing all event types emitted by the
// Codex CLI exec JSON stream. Use the Type field to determine which other
// fields are relevant.
type ThreadEvent struct {
	Type     EventType    `json:"type"`
	ThreadID string       `json:"thread_id,omitempty"` // thread.started
	Usage    *Usage       `json:"usage,omitempty"`     // turn.completed
	Error    *ThreadError `json:"error,omitempty"`     // turn.failed
	Item     *ThreadItem  `json:"item,omitempty"`      // item.started/updated/completed
	Message  string       `json:"message,omitempty"`   // error event
}
