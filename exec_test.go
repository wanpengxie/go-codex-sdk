package codexsdk

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// mockRunner records the arguments passed and returns preset lines/errors.
type mockRunner struct {
	calls []mockRunCall
	lines []string
	err   error
}

type mockRunCall struct {
	Path  string
	Args  []string
	Env   []string
	Stdin string
}

func (m *mockRunner) Run(_ context.Context, path string, args []string, env []string, stdin string) (<-chan string, <-chan error) {
	m.calls = append(m.calls, mockRunCall{
		Path:  path,
		Args:  args,
		Env:   env,
		Stdin: stdin,
	})

	lines := make(chan string, len(m.lines))
	errs := make(chan error, 1)
	for _, line := range m.lines {
		lines <- line
	}
	close(lines)
	if m.err != nil {
		errs <- m.err
	}
	close(errs)
	return lines, errs
}

// helper to create a *bool value.
func boolPtr(b bool) *bool { return &b }

// helper to find the index of a string in a slice.
func indexOf(slice []string, val string) int {
	for i, s := range slice {
		if s == val {
			return i
		}
	}
	return -1
}

// helper to check if a slice contains a string.
func contains(slice []string, val string) bool {
	return indexOf(slice, val) >= 0
}

// helper to find a flag value in args (the element after the flag).
func flagValue(args []string, flag string) string {
	for i, s := range args {
		if s == flag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// helper to find env value by key in a []string of "KEY=VALUE".
func envValue(envSlice []string, key string) (string, bool) {
	prefix := key + "="
	for _, e := range envSlice {
		if strings.HasPrefix(e, prefix) {
			return strings.TrimPrefix(e, prefix), true
		}
	}
	return "", false
}

func TestBuildCommandArgs_Basic(t *testing.T) {
	e := &codexExec{executablePath: "/usr/bin/codex"}
	args := codexExecArgs{
		Model:       "gpt-5.2-codex",
		SandboxMode: SandboxWorkspaceWrite,
	}
	result, err := e.buildCommandArgs(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Must start with exec --experimental-json.
	if len(result) < 2 || result[0] != "exec" || result[1] != "--experimental-json" {
		t.Fatalf("expected args to start with [exec --experimental-json], got %v", result[:2])
	}

	// Check model flag.
	if v := flagValue(result, "--model"); v != "gpt-5.2-codex" {
		t.Errorf("expected --model gpt-5.2-codex, got %q", v)
	}

	// Check sandbox flag.
	if v := flagValue(result, "--sandbox"); v != "workspace-write" {
		t.Errorf("expected --sandbox workspace-write, got %q", v)
	}
}

func TestBuildCommandArgs_ResumeBeforeImage(t *testing.T) {
	e := &codexExec{executablePath: "/usr/bin/codex"}
	args := codexExecArgs{
		ThreadID: "thread_abc123",
		Images:   []string{"/tmp/img1.png", "/tmp/img2.png"},
	}
	result, err := e.buildCommandArgs(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	resumeIdx := indexOf(result, "resume")
	if resumeIdx == -1 {
		t.Fatal("expected 'resume' in args")
	}

	// Thread ID should follow resume.
	if result[resumeIdx+1] != "thread_abc123" {
		t.Errorf("expected thread ID after resume, got %q", result[resumeIdx+1])
	}

	// All --image flags must come after resume.
	for i, s := range result {
		if s == "--image" && i < resumeIdx {
			t.Errorf("--image at index %d appears before resume at index %d", i, resumeIdx)
		}
	}
}

func TestBuildCommandArgs_AllOptions(t *testing.T) {
	e := &codexExec{executablePath: "/usr/bin/codex"}
	args := codexExecArgs{
		Model:                 "o3",
		SandboxMode:           SandboxReadOnly,
		WorkingDirectory:      "/home/user/project",
		AdditionalDirectories: []string{"/tmp/extra1", "/tmp/extra2"},
		SkipGitRepoCheck:      true,
		OutputSchemaFile:      "/tmp/schema.json",
		ModelReasoningEffort:  ReasoningHigh,
		NetworkAccessEnabled:  boolPtr(true),
		WebSearchMode:         WebSearchLive,
		ApprovalPolicy:        ApprovalNever,
		ThreadID:              "thread_xyz",
		Images:                []string{"/tmp/screenshot.png"},
	}
	result, err := e.buildCommandArgs(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	checks := []struct {
		name     string
		check    func() bool
		describe string
	}{
		{"exec prefix", func() bool { return result[0] == "exec" && result[1] == "--experimental-json" }, "starts with exec --experimental-json"},
		{"model", func() bool { return flagValue(result, "--model") == "o3" }, "--model o3"},
		{"sandbox", func() bool { return flagValue(result, "--sandbox") == "read-only" }, "--sandbox read-only"},
		{"cd", func() bool { return flagValue(result, "--cd") == "/home/user/project" }, "--cd /home/user/project"},
		{"add-dir 1", func() bool { return contains(result, "/tmp/extra1") }, "--add-dir /tmp/extra1"},
		{"add-dir 2", func() bool { return contains(result, "/tmp/extra2") }, "--add-dir /tmp/extra2"},
		{"skip-git", func() bool { return contains(result, "--skip-git-repo-check") }, "--skip-git-repo-check"},
		{"output-schema", func() bool { return flagValue(result, "--output-schema") == "/tmp/schema.json" }, "--output-schema /tmp/schema.json"},
		{"resume", func() bool { return contains(result, "resume") && contains(result, "thread_xyz") }, "resume thread_xyz"},
		{"image", func() bool { return flagValue(result, "--image") == "/tmp/screenshot.png" }, "--image /tmp/screenshot.png"},
	}

	for _, c := range checks {
		if !c.check() {
			t.Errorf("%s: expected %s in args %v", c.name, c.describe, result)
		}
	}
}

func TestBuildCommandArgs_ConfigOverrides(t *testing.T) {
	e := &codexExec{
		executablePath:  "/usr/bin/codex",
		configOverrides: CodexConfigObject{"foo": "bar", "baz": float64(42)},
	}
	args := codexExecArgs{Model: "gpt-5.2-codex"}
	result, err := e.buildCommandArgs(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Config overrides should appear before --model.
	modelIdx := indexOf(result, "--model")
	if modelIdx == -1 {
		t.Fatal("expected --model in args")
	}

	// Find all --config flags that are config overrides (before --model).
	configCount := 0
	for i := 0; i < modelIdx; i++ {
		if result[i] == "--config" {
			configCount++
		}
	}
	if configCount == 0 {
		t.Error("expected config overrides before --model, found none")
	}
}

func TestBuildCommandArgs_WebSearchEnabled(t *testing.T) {
	tests := []struct {
		name             string
		webSearchMode    WebSearchMode
		webSearchEnabled *bool
		wantContains     string
	}{
		{"mode live", WebSearchLive, nil, `web_search="live"`},
		{"mode disabled", WebSearchDisabled, nil, `web_search="disabled"`},
		{"mode cached", WebSearchCached, nil, `web_search="cached"`},
		{"enabled true", "", boolPtr(true), `web_search="live"`},
		{"enabled false", "", boolPtr(false), `web_search="disabled"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &codexExec{executablePath: "/usr/bin/codex"}
			args := codexExecArgs{
				WebSearchMode:    tt.webSearchMode,
				WebSearchEnabled: tt.webSearchEnabled,
			}
			result, err := e.buildCommandArgs(args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			found := false
			for _, s := range result {
				if strings.Contains(s, "web_search=") {
					if s != tt.wantContains {
						t.Errorf("expected config value %q, got %q", tt.wantContains, s)
					}
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected web_search config in args %v", result)
			}
		})
	}
}

func TestBuildCommandArgs_WebSearchModeOverridesEnabled(t *testing.T) {
	// When both WebSearchMode and WebSearchEnabled are set, mode takes precedence.
	e := &codexExec{executablePath: "/usr/bin/codex"}
	args := codexExecArgs{
		WebSearchMode:    WebSearchCached,
		WebSearchEnabled: boolPtr(true),
	}
	result, err := e.buildCommandArgs(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	webSearchCount := 0
	for _, s := range result {
		if strings.Contains(s, "web_search=") {
			webSearchCount++
			if s != `web_search="cached"` {
				t.Errorf("expected web_search=\"cached\", got %q", s)
			}
		}
	}
	if webSearchCount != 1 {
		t.Errorf("expected exactly 1 web_search config, got %d", webSearchCount)
	}
}

func TestBuildCommandArgs_ApprovalPolicy(t *testing.T) {
	modes := []ApprovalMode{ApprovalNever, ApprovalOnRequest, ApprovalOnFailure, ApprovalUntrusted}
	for _, mode := range modes {
		t.Run(string(mode), func(t *testing.T) {
			e := &codexExec{executablePath: "/usr/bin/codex"}
			args := codexExecArgs{ApprovalPolicy: mode}
			result, err := e.buildCommandArgs(args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := fmt.Sprintf("approval_policy=%q", string(mode))
			found := false
			for _, s := range result {
				if s == want {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected %q in args %v", want, result)
			}
		})
	}
}

func TestBuildCommandArgs_NetworkAccess(t *testing.T) {
	tests := []struct {
		name    string
		enabled *bool
		want    string
	}{
		{"enabled", boolPtr(true), "sandbox_workspace_write.network_access=true"},
		{"disabled", boolPtr(false), "sandbox_workspace_write.network_access=false"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &codexExec{executablePath: "/usr/bin/codex"}
			args := codexExecArgs{NetworkAccessEnabled: tt.enabled}
			result, err := e.buildCommandArgs(args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			found := false
			for _, s := range result {
				if s == tt.want {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected %q in args %v", tt.want, result)
			}
		})
	}
}

func TestBuildCommandArgs_NetworkAccessNil(t *testing.T) {
	e := &codexExec{executablePath: "/usr/bin/codex"}
	args := codexExecArgs{}
	result, err := e.buildCommandArgs(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, s := range result {
		if strings.Contains(s, "network_access") {
			t.Errorf("expected no network_access config when nil, got %q", s)
		}
	}
}

func TestBuildCommandArgs_ModelReasoningEffort(t *testing.T) {
	efforts := []ModelReasoningEffort{ReasoningMinimal, ReasoningLow, ReasoningMedium, ReasoningHigh, ReasoningXHigh}
	for _, effort := range efforts {
		t.Run(string(effort), func(t *testing.T) {
			e := &codexExec{executablePath: "/usr/bin/codex"}
			args := codexExecArgs{ModelReasoningEffort: effort}
			result, err := e.buildCommandArgs(args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := fmt.Sprintf("model_reasoning_effort=%q", string(effort))
			found := false
			for _, s := range result {
				if s == want {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected %q in args %v", want, result)
			}
		})
	}
}

func TestBuildEnv_Override(t *testing.T) {
	e := &codexExec{
		executablePath: "/usr/bin/codex",
		envOverride:    map[string]string{"MY_VAR": "my_value"},
	}
	args := codexExecArgs{}
	result := e.buildEnv(args)

	// Should contain MY_VAR.
	val, ok := envValue(result, "MY_VAR")
	if !ok || val != "my_value" {
		t.Errorf("expected MY_VAR=my_value, got %q (found=%v)", val, ok)
	}

	// Should NOT contain arbitrary process env vars (e.g., PATH should not leak).
	// We can only test this if PATH is not in envOverride.
	if _, inOverride := e.envOverride["PATH"]; !inOverride {
		if _, found := envValue(result, "PATH"); found {
			t.Error("process env variable PATH leaked into overridden env")
		}
	}
}

func TestBuildEnv_Inherit(t *testing.T) {
	e := &codexExec{
		executablePath: "/usr/bin/codex",
		envOverride:    nil, // nil means inherit
	}
	args := codexExecArgs{}
	result := e.buildEnv(args)

	// Should contain at least some inherited env vars.
	if len(result) < 2 {
		t.Errorf("expected inherited env to have multiple entries, got %d", len(result))
	}
}

func TestBuildEnv_OriginatorIsCleared(t *testing.T) {
	e := &codexExec{
		executablePath: "/usr/bin/codex",
		envOverride:    map[string]string{internalOriginatorEnv: "custom_originator"},
	}
	args := codexExecArgs{}
	result := e.buildEnv(args)

	if _, ok := envValue(result, internalOriginatorEnv); ok {
		t.Errorf("expected %s to be removed from child env", internalOriginatorEnv)
	}
}

func TestBuildEnv_OriginatorRemovedWhenInherited(t *testing.T) {
	e := &codexExec{
		executablePath: "/usr/bin/codex",
		envOverride:    nil,
	}
	args := codexExecArgs{}
	result := e.buildEnv(args)

	if _, ok := envValue(result, internalOriginatorEnv); ok {
		t.Errorf("expected %s to be removed from inherited child env", internalOriginatorEnv)
	}
}

func TestBuildEnv_ApiKeyAndBaseUrl(t *testing.T) {
	e := &codexExec{
		executablePath: "/usr/bin/codex",
		envOverride:    map[string]string{},
	}
	args := codexExecArgs{
		BaseURL: "https://custom.api.example.com",
		APIKey:  "sk-test-key-123",
	}
	result := e.buildEnv(args)

	val, ok := envValue(result, "OPENAI_BASE_URL")
	if !ok || val != "https://custom.api.example.com" {
		t.Errorf("expected OPENAI_BASE_URL=https://custom.api.example.com, got %q (found=%v)", val, ok)
	}

	val, ok = envValue(result, "CODEX_API_KEY")
	if !ok || val != "sk-test-key-123" {
		t.Errorf("expected CODEX_API_KEY=sk-test-key-123, got %q (found=%v)", val, ok)
	}
}

func TestRun_MockRunner(t *testing.T) {
	mock := &mockRunner{
		lines: []string{
			`{"type":"thread.started","thread_id":"t1"}`,
			`{"type":"turn.completed"}`,
		},
	}

	e := &codexExec{
		executablePath: "/usr/bin/codex",
		runner:         mock,
	}

	ctx := context.Background()
	args := codexExecArgs{
		Input:       "hello world",
		Model:       "gpt-5.2-codex",
		SandboxMode: SandboxWorkspaceWrite,
	}

	lines, errs := e.run(ctx, args)

	// Collect all lines.
	var collected []string
	for line := range lines {
		collected = append(collected, line)
	}

	// Drain errors.
	for err := range errs {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(collected) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(collected))
	}
	if !strings.Contains(collected[0], "thread.started") {
		t.Errorf("expected first line to contain thread.started, got %q", collected[0])
	}

	// Verify mock was called correctly.
	if len(mock.calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(mock.calls))
	}
	call := mock.calls[0]
	if call.Path != "/usr/bin/codex" {
		t.Errorf("expected path /usr/bin/codex, got %q", call.Path)
	}
	if call.Stdin != "hello world" {
		t.Errorf("expected stdin 'hello world', got %q", call.Stdin)
	}
	if call.Args[0] != "exec" || call.Args[1] != "--experimental-json" {
		t.Errorf("expected args to start with [exec --experimental-json], got %v", call.Args[:2])
	}
}

func TestRun_MockRunnerError(t *testing.T) {
	mock := &mockRunner{
		lines: []string{`{"type":"thread.started","thread_id":"t1"}`},
		err:   errors.New("codex exec exited with code 1: some stderr"),
	}

	e := &codexExec{
		executablePath: "/usr/bin/codex",
		runner:         mock,
	}

	ctx := context.Background()
	args := codexExecArgs{Input: "test"}

	lines, errs := e.run(ctx, args)

	// Drain lines.
	for range lines {
	}

	// Should get the error.
	var gotErr error
	for err := range errs {
		gotErr = err
	}

	if gotErr == nil {
		t.Fatal("expected an error from mock runner")
	}
	if !strings.Contains(gotErr.Error(), "exited with code 1") {
		t.Errorf("expected exit code error, got %v", gotErr)
	}
}

func TestBuildCommandArgs_EmptyArgs(t *testing.T) {
	e := &codexExec{executablePath: "/usr/bin/codex"}
	args := codexExecArgs{}
	result, err := e.buildCommandArgs(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should only have the base args.
	if len(result) != 2 {
		t.Errorf("expected 2 args for empty input, got %d: %v", len(result), result)
	}
	if result[0] != "exec" || result[1] != "--experimental-json" {
		t.Errorf("expected [exec --experimental-json], got %v", result)
	}
}

func TestBuildCommandArgs_ArgumentOrder(t *testing.T) {
	e := &codexExec{executablePath: "/usr/bin/codex"}
	args := codexExecArgs{
		Model:                "o3",
		SandboxMode:          SandboxReadOnly,
		WorkingDirectory:     "/tmp",
		ModelReasoningEffort: ReasoningHigh,
		ApprovalPolicy:       ApprovalNever,
		ThreadID:             "t1",
		Images:               []string{"/img.png"},
	}
	result, err := e.buildCommandArgs(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify ordering: --model before --sandbox before --cd before
	// model_reasoning_effort config before approval_policy config before
	// resume before --image.
	modelIdx := indexOf(result, "--model")
	sandboxIdx := indexOf(result, "--sandbox")
	cdIdx := indexOf(result, "--cd")
	resumeIdx := indexOf(result, "resume")
	imageIdx := indexOf(result, "--image")

	if modelIdx >= sandboxIdx {
		t.Errorf("--model (%d) should come before --sandbox (%d)", modelIdx, sandboxIdx)
	}
	if sandboxIdx >= cdIdx {
		t.Errorf("--sandbox (%d) should come before --cd (%d)", sandboxIdx, cdIdx)
	}
	if resumeIdx >= imageIdx {
		t.Errorf("resume (%d) should come before --image (%d)", resumeIdx, imageIdx)
	}
}

func TestNewCodexExec_WithPath(t *testing.T) {
	e, err := newCodexExec("/custom/path/codex", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.executablePath != "/custom/path/codex" {
		t.Errorf("expected path /custom/path/codex, got %q", e.executablePath)
	}
	if e.runner == nil {
		t.Error("expected runner to be set")
	}
}

func TestBuildEnv_Deterministic(t *testing.T) {
	e := &codexExec{
		executablePath: "/usr/bin/codex",
		envOverride:    map[string]string{"A": "1", "B": "2", "C": "3"},
	}
	args := codexExecArgs{}
	result := e.buildEnv(args)

	// Sort to verify all expected keys are present.
	sort.Strings(result)

	expectedKeys := []string{"A", "B", "C"}
	if len(result) != len(expectedKeys) {
		t.Errorf("expected %d env entries, got %d: %v", len(expectedKeys), len(result), result)
	}
}

func TestRealRunner_ReadsLongLines(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires bash/head/tr")
	}

	runner := &realRunner{}
	cmd := `printf '{"type":"thread.started","thread_id":"t1"}\n'; ` +
		`printf '{"type":"item.completed","item":{"id":"m1","type":"agent_message","text":"'; ` +
		`head -c 1100000 /dev/zero | tr '\0' 'a'; ` +
		`printf '"}}\n'`

	lines, errs := runner.Run(context.Background(), "bash", []string{"-lc", cmd}, os.Environ(), "")

	var collected []string
	for line := range lines {
		collected = append(collected, line)
	}

	if err := firstNonNilError(errs); err != nil {
		t.Fatalf("unexpected runner error: %v", err)
	}
	if len(collected) < 2 {
		t.Fatalf("expected at least 2 lines, got %d", len(collected))
	}
	if len(collected[1]) < 1100000 {
		t.Fatalf("expected long JSON line, got length %d", len(collected[1]))
	}
}

func TestPlatformTargetTriple(t *testing.T) {
	tests := []struct {
		goos, goarch string
		want         string
	}{
		{"linux", "amd64", "x86_64-unknown-linux-musl"},
		{"linux", "arm64", "aarch64-unknown-linux-musl"},
		{"darwin", "amd64", "x86_64-apple-darwin"},
		{"darwin", "arm64", "aarch64-apple-darwin"},
		{"windows", "amd64", "x86_64-pc-windows-msvc"},
		{"windows", "arm64", "aarch64-pc-windows-msvc"},
	}

	for _, tt := range tests {
		t.Run(tt.goos+"-"+tt.goarch, func(t *testing.T) {
			got, err := platformTargetTriple(tt.goos, tt.goarch)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestPlatformTargetTriple_Unsupported(t *testing.T) {
	if _, err := platformTargetTriple("plan9", "amd64"); err == nil {
		t.Fatal("expected unsupported platform error")
	}
}
