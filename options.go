package codexsdk

// SandboxMode controls the filesystem sandbox policy for the Codex CLI.
type SandboxMode string

const (
	SandboxReadOnly         SandboxMode = "read-only"
	SandboxWorkspaceWrite   SandboxMode = "workspace-write"
	SandboxDangerFullAccess SandboxMode = "danger-full-access"
)

// ModelReasoningEffort controls how much reasoning effort the model should use.
type ModelReasoningEffort string

const (
	ReasoningMinimal ModelReasoningEffort = "minimal"
	ReasoningLow     ModelReasoningEffort = "low"
	ReasoningMedium  ModelReasoningEffort = "medium"
	ReasoningHigh    ModelReasoningEffort = "high"
	ReasoningXHigh   ModelReasoningEffort = "xhigh"
)

// WebSearchMode controls web search behavior.
type WebSearchMode string

const (
	WebSearchDisabled WebSearchMode = "disabled"
	WebSearchCached   WebSearchMode = "cached"
	WebSearchLive     WebSearchMode = "live"
)

// ApprovalMode controls when the agent asks for user approval.
type ApprovalMode string

const (
	ApprovalNever     ApprovalMode = "never"
	ApprovalOnRequest ApprovalMode = "on-request"
	ApprovalOnFailure ApprovalMode = "on-failure"
	ApprovalUntrusted ApprovalMode = "untrusted"
)

// CodexConfigObject is a JSON-like configuration object whose values can be
// strings, numbers (float64), booleans, arrays, or nested objects.
type CodexConfigObject = map[string]interface{}

// CodexOptions configures how the SDK locates and launches the Codex CLI.
type CodexOptions struct {
	// CodexPathOverride overrides the path to the Codex CLI binary.
	CodexPathOverride string `json:"codex_path_override,omitempty"`
	// BaseURL overrides the OpenAI API base URL.
	BaseURL string `json:"base_url,omitempty"`
	// APIKey sets the API key for authentication.
	APIKey string `json:"api_key,omitempty"`
	// Config provides additional --config key=value overrides for the CLI.
	Config CodexConfigObject `json:"config,omitempty"`
	// Env sets environment variables for the CLI process. When provided, the
	// SDK does not inherit the parent process environment.
	Env map[string]string `json:"env,omitempty"`
}

// ThreadOptions configures thread-level behavior.
type ThreadOptions struct {
	// Model specifies which model to use.
	Model string `json:"model,omitempty"`
	// SandboxMode sets the sandbox policy.
	SandboxMode SandboxMode `json:"sandbox_mode,omitempty"`
	// WorkingDirectory sets the working directory for the CLI.
	WorkingDirectory string `json:"working_directory,omitempty"`
	// SkipGitRepoCheck skips the git repository check.
	SkipGitRepoCheck bool `json:"skip_git_repo_check,omitempty"`
	// ModelReasoningEffort controls model reasoning effort.
	ModelReasoningEffort ModelReasoningEffort `json:"model_reasoning_effort,omitempty"`
	// NetworkAccessEnabled enables/disables network access. Use a pointer to
	// distinguish between unset and false.
	NetworkAccessEnabled *bool `json:"network_access_enabled,omitempty"`
	// WebSearchMode controls web search behavior.
	WebSearchMode WebSearchMode `json:"web_search_mode,omitempty"`
	// WebSearchEnabled is the legacy toggle for web search. Use a pointer to
	// distinguish between unset and false.
	WebSearchEnabled *bool `json:"web_search_enabled,omitempty"`
	// ApprovalPolicy controls when the agent asks for approval.
	ApprovalPolicy ApprovalMode `json:"approval_policy,omitempty"`
	// AdditionalDirectories adds extra directories to the sandbox.
	AdditionalDirectories []string `json:"additional_directories,omitempty"`
}

// TurnOptions configures a single turn within a thread.
type TurnOptions struct {
	// OutputSchema is a JSON schema describing the expected agent output.
	OutputSchema interface{} `json:"output_schema,omitempty"`
}
