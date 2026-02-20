package codexsdk

// ItemType represents the type of a thread item.
type ItemType string

const (
	ItemAgentMessage     ItemType = "agent_message"
	ItemReasoning        ItemType = "reasoning"
	ItemCommandExecution ItemType = "command_execution"
	ItemFileChange       ItemType = "file_change"
	ItemMcpToolCall      ItemType = "mcp_tool_call"
	ItemWebSearch        ItemType = "web_search"
	ItemTodoList         ItemType = "todo_list"
	ItemError            ItemType = "error"
)

// CommandExecutionStatus represents the status of a command execution.
type CommandExecutionStatus string

const (
	CommandStatusInProgress CommandExecutionStatus = "in_progress"
	CommandStatusCompleted  CommandExecutionStatus = "completed"
	CommandStatusFailed     CommandExecutionStatus = "failed"
)

// PatchChangeKind indicates the type of a file change.
type PatchChangeKind string

const (
	PatchChangeAdd    PatchChangeKind = "add"
	PatchChangeDelete PatchChangeKind = "delete"
	PatchChangeUpdate PatchChangeKind = "update"
)

// PatchApplyStatus indicates whether a patch succeeded or failed.
type PatchApplyStatus string

const (
	PatchStatusCompleted PatchApplyStatus = "completed"
	PatchStatusFailed    PatchApplyStatus = "failed"
)

// McpToolCallStatus represents the status of an MCP tool call.
type McpToolCallStatus string

const (
	McpStatusInProgress McpToolCallStatus = "in_progress"
	McpStatusCompleted  McpToolCallStatus = "completed"
	McpStatusFailed     McpToolCallStatus = "failed"
)

// FileUpdateChange represents a single file change within a patch.
type FileUpdateChange struct {
	Path string          `json:"path"`
	Kind PatchChangeKind `json:"kind"`
}

// McpToolResult holds the result payload from an MCP server.
type McpToolResult struct {
	Content           []interface{} `json:"content"`
	StructuredContent interface{}   `json:"structured_content,omitempty"`
}

// McpToolError holds the error message from a failed MCP tool call.
type McpToolError struct {
	Message string `json:"message"`
}

// TodoItem represents an item in the agent's to-do list.
type TodoItem struct {
	Text      string `json:"text"`
	Completed bool   `json:"completed"`
}

// ThreadItem is a flat struct for all item types emitted by the Codex CLI.
// Check the Type field to know which fields are valid.
type ThreadItem struct {
	ID   string   `json:"id"`
	Type ItemType `json:"type"`

	// AgentMessage, Reasoning
	Text string `json:"text,omitempty"`

	// Error item
	ItemMessage string `json:"message,omitempty"`

	// CommandExecution
	Command          string `json:"command,omitempty"`
	AggregatedOutput string `json:"aggregated_output,omitempty"`
	ExitCode         *int   `json:"exit_code,omitempty"`
	Status           string `json:"status,omitempty"` // used by multiple types

	// FileChange
	Changes []FileUpdateChange `json:"changes,omitempty"`

	// McpToolCall
	Server    string         `json:"server,omitempty"`
	Tool      string         `json:"tool,omitempty"`
	Arguments interface{}    `json:"arguments,omitempty"`
	Result    *McpToolResult `json:"result,omitempty"`
	McpError  *McpToolError  `json:"error,omitempty"`

	// WebSearch
	Query string `json:"query,omitempty"`

	// TodoList
	Items []TodoItem `json:"items,omitempty"`
}
