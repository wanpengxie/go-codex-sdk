package codexsdk

import (
	"testing"
)

func TestNew_WithCodexPathOverride(t *testing.T) {
	client, err := New(CodexOptions{
		CodexPathOverride: "/custom/path/codex",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.exec.executablePath != "/custom/path/codex" {
		t.Errorf("expected exec path '/custom/path/codex', got %q", client.exec.executablePath)
	}
}

func TestStartThread_ReturnsThread(t *testing.T) {
	client, err := New(CodexOptions{
		CodexPathOverride: "/usr/bin/codex",
		APIKey:            "sk-test",
		BaseURL:           "https://api.example.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	opts := ThreadOptions{
		Model:       "gpt-5.2-codex",
		SandboxMode: SandboxWorkspaceWrite,
	}
	thread := client.StartThread(opts)

	if thread.ID() != "" {
		t.Errorf("expected empty thread ID for new thread, got %q", thread.ID())
	}
	if thread.threadOptions.Model != "gpt-5.2-codex" {
		t.Errorf("expected model 'gpt-5.2-codex', got %q", thread.threadOptions.Model)
	}
	if thread.threadOptions.SandboxMode != SandboxWorkspaceWrite {
		t.Errorf("expected sandbox mode 'workspace-write', got %q", thread.threadOptions.SandboxMode)
	}
	if thread.options.APIKey != "sk-test" {
		t.Errorf("expected API key 'sk-test', got %q", thread.options.APIKey)
	}
	if thread.options.BaseURL != "https://api.example.com" {
		t.Errorf("expected base URL 'https://api.example.com', got %q", thread.options.BaseURL)
	}
}

func TestResumeThread_SetsID(t *testing.T) {
	client, err := New(CodexOptions{
		CodexPathOverride: "/usr/bin/codex",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	opts := ThreadOptions{Model: "o4-mini"}
	thread := client.ResumeThread("thread-abc-123", opts)

	if thread.ID() != "thread-abc-123" {
		t.Errorf("expected thread ID 'thread-abc-123', got %q", thread.ID())
	}
	if thread.threadOptions.Model != "o4-mini" {
		t.Errorf("expected model 'o4-mini', got %q", thread.threadOptions.Model)
	}
}

func TestCodex_EnvOverride(t *testing.T) {
	client, err := New(CodexOptions{
		CodexPathOverride: "/usr/bin/codex",
		Env: map[string]string{
			"MY_CUSTOM_VAR": "custom_value",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client.exec.envOverride == nil {
		t.Fatal("expected envOverride to be set")
	}
	if v, ok := client.exec.envOverride["MY_CUSTOM_VAR"]; !ok || v != "custom_value" {
		t.Errorf("expected MY_CUSTOM_VAR=custom_value, got %q (found=%v)", v, ok)
	}
}

func TestCodex_ConfigOverrides(t *testing.T) {
	client, err := New(CodexOptions{
		CodexPathOverride: "/usr/bin/codex",
		Config: CodexConfigObject{
			"foo": "bar",
			"baz": float64(42),
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client.exec.configOverrides == nil {
		t.Fatal("expected configOverrides to be set")
	}
	if v, ok := client.exec.configOverrides["foo"]; !ok || v != "bar" {
		t.Errorf("expected foo=bar in config overrides, got %v", v)
	}
	if v, ok := client.exec.configOverrides["baz"]; !ok || v != float64(42) {
		t.Errorf("expected baz=42 in config overrides, got %v", v)
	}
}
