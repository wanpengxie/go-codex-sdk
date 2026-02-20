package codexsdk

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type blockingUntilCanceledRunner struct {
	firstLine string
}

func (r *blockingUntilCanceledRunner) Run(ctx context.Context, _ string, _ []string, _ []string, _ string) (<-chan string, <-chan error) {
	lines := make(chan string, 1)
	errs := make(chan error, 1)

	go func() {
		defer close(lines)
		defer close(errs)

		lines <- r.firstLine
		for {
			select {
			case lines <- `{"type":"turn.started"}`:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}
	}()

	return lines, errs
}

func TestThread_Run_BasicTurn(t *testing.T) {
	exec, _ := newTestExec([]string{
		threadStartedLine("thread-001"),
		turnStartedLine(),
		itemCompletedLine(ThreadItem{ID: "msg-1", Type: ItemAgentMessage, Text: "Hello!"}),
		turnCompletedLine(Usage{InputTokens: 42, CachedInputTokens: 12, OutputTokens: 5}),
	})

	thread := &Thread{
		exec:    exec,
		options: CodexOptions{},
		threadOptions: ThreadOptions{
			Model:       "gpt-5.2-codex",
			SandboxMode: SandboxWorkspaceWrite,
		},
	}

	turn, err := thread.Run(context.Background(), StringInput("Hi"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if turn.FinalResponse != "Hello!" {
		t.Errorf("expected FinalResponse 'Hello!', got %q", turn.FinalResponse)
	}

	if len(turn.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(turn.Items))
	}
	if turn.Items[0].ID != "msg-1" {
		t.Errorf("expected item ID 'msg-1', got %q", turn.Items[0].ID)
	}
	if turn.Items[0].Type != ItemAgentMessage {
		t.Errorf("expected item type agent_message, got %q", turn.Items[0].Type)
	}

	if turn.Usage == nil {
		t.Fatal("expected usage to be set")
	}
	if turn.Usage.InputTokens != 42 {
		t.Errorf("expected 42 input tokens, got %d", turn.Usage.InputTokens)
	}
	if turn.Usage.CachedInputTokens != 12 {
		t.Errorf("expected 12 cached input tokens, got %d", turn.Usage.CachedInputTokens)
	}
	if turn.Usage.OutputTokens != 5 {
		t.Errorf("expected 5 output tokens, got %d", turn.Usage.OutputTokens)
	}
}

func TestThread_Run_MultipleItems(t *testing.T) {
	exec, _ := newTestExec([]string{
		threadStartedLine("thread-002"),
		turnStartedLine(),
		itemCompletedLine(ThreadItem{ID: "r-1", Type: ItemReasoning, Text: "Thinking..."}),
		itemCompletedLine(ThreadItem{ID: "cmd-1", Type: ItemCommandExecution, Command: "ls -la", Status: "completed"}),
		itemCompletedLine(ThreadItem{ID: "msg-1", Type: ItemAgentMessage, Text: "Done!"}),
		turnCompletedLine(Usage{InputTokens: 100, OutputTokens: 20}),
	})

	thread := &Thread{exec: exec, options: CodexOptions{}, threadOptions: ThreadOptions{}}

	turn, err := thread.Run(context.Background(), StringInput("Do something"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(turn.Items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(turn.Items))
	}
	if turn.Items[0].Type != ItemReasoning {
		t.Errorf("expected first item to be reasoning, got %q", turn.Items[0].Type)
	}
	if turn.Items[1].Type != ItemCommandExecution {
		t.Errorf("expected second item to be command_execution, got %q", turn.Items[1].Type)
	}
	if turn.Items[2].Type != ItemAgentMessage {
		t.Errorf("expected third item to be agent_message, got %q", turn.Items[2].Type)
	}
	if turn.FinalResponse != "Done!" {
		t.Errorf("expected FinalResponse 'Done!', got %q", turn.FinalResponse)
	}
}

func TestThread_RunStreamed_Events(t *testing.T) {
	exec, _ := newTestExec([]string{
		threadStartedLine("thread-003"),
		turnStartedLine(),
		itemCompletedLine(ThreadItem{ID: "msg-1", Type: ItemAgentMessage, Text: "Streamed!"}),
		turnCompletedLine(Usage{InputTokens: 10, OutputTokens: 3}),
	})

	thread := &Thread{exec: exec, options: CodexOptions{}, threadOptions: ThreadOptions{}}

	streamed := thread.RunStreamed(context.Background(), StringInput("Stream test"))

	var events []ThreadEvent
	for event := range streamed.Events {
		events = append(events, event)
	}

	if err := streamed.Err(); err != nil {
		t.Fatalf("unexpected streaming error: %v", err)
	}

	if len(events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(events))
	}
	if events[0].Type != EventThreadStarted {
		t.Errorf("expected first event to be thread.started, got %q", events[0].Type)
	}
	if events[1].Type != EventTurnStarted {
		t.Errorf("expected second event to be turn.started, got %q", events[1].Type)
	}
	if events[2].Type != EventItemCompleted {
		t.Errorf("expected third event to be item.completed, got %q", events[2].Type)
	}
	if events[3].Type != EventTurnCompleted {
		t.Errorf("expected fourth event to be turn.completed, got %q", events[3].Type)
	}
}

func TestThread_Run_SetsThreadID(t *testing.T) {
	exec, _ := newTestExec([]string{
		threadStartedLine("thread-id-from-event"),
		turnStartedLine(),
		turnCompletedLine(Usage{}),
	})

	thread := &Thread{exec: exec, options: CodexOptions{}, threadOptions: ThreadOptions{}}

	if thread.ID() != "" {
		t.Errorf("expected empty thread ID before run, got %q", thread.ID())
	}

	_, err := thread.Run(context.Background(), StringInput("test"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if thread.ID() != "thread-id-from-event" {
		t.Errorf("expected thread ID 'thread-id-from-event', got %q", thread.ID())
	}
}

func TestThread_Run_MultipleTurns(t *testing.T) {
	// First turn sets the thread ID.
	exec1, mock1 := newTestExec([]string{
		threadStartedLine("persistent-thread-id"),
		turnStartedLine(),
		itemCompletedLine(ThreadItem{ID: "msg-1", Type: ItemAgentMessage, Text: "First turn"}),
		turnCompletedLine(Usage{InputTokens: 10, OutputTokens: 2}),
	})

	thread := &Thread{exec: exec1, options: CodexOptions{}, threadOptions: ThreadOptions{Model: "gpt-5.2-codex"}}

	_, err := thread.Run(context.Background(), StringInput("first"))
	if err != nil {
		t.Fatalf("first turn error: %v", err)
	}

	if thread.ID() != "persistent-thread-id" {
		t.Fatalf("expected thread ID 'persistent-thread-id', got %q", thread.ID())
	}

	// Second turn should pass the thread ID in args.
	mock1.lines = []string{
		turnStartedLine(),
		itemCompletedLine(ThreadItem{ID: "msg-2", Type: ItemAgentMessage, Text: "Second turn"}),
		turnCompletedLine(Usage{InputTokens: 20, OutputTokens: 4}),
	}
	mock1.calls = nil // reset call tracking

	turn2, err := thread.Run(context.Background(), StringInput("second"))
	if err != nil {
		t.Fatalf("second turn error: %v", err)
	}

	if turn2.FinalResponse != "Second turn" {
		t.Errorf("expected 'Second turn', got %q", turn2.FinalResponse)
	}

	// Verify the second call passed "resume" with the thread ID.
	if len(mock1.calls) != 1 {
		t.Fatalf("expected 1 call for second turn, got %d", len(mock1.calls))
	}
	args := mock1.calls[0].Args
	resumeFound := false
	for i, arg := range args {
		if arg == "resume" && i+1 < len(args) && args[i+1] == "persistent-thread-id" {
			resumeFound = true
			break
		}
	}
	if !resumeFound {
		t.Errorf("expected 'resume persistent-thread-id' in args, got %v", args)
	}
}

func TestThread_Run_TurnFailed(t *testing.T) {
	exec, _ := newTestExec([]string{
		threadStartedLine("thread-fail"),
		turnStartedLine(),
		turnFailedLine("something went wrong"),
	})

	thread := &Thread{exec: exec, options: CodexOptions{}, threadOptions: ThreadOptions{}}

	_, err := thread.Run(context.Background(), StringInput("fail"))
	if err == nil {
		t.Fatal("expected error from turn.failed")
	}
	if !strings.Contains(err.Error(), "something went wrong") {
		t.Errorf("expected error to contain 'something went wrong', got %q", err.Error())
	}
}

func TestThread_Run_ParseError(t *testing.T) {
	exec, _ := newTestExec([]string{
		"this is not valid json",
	})

	thread := &Thread{exec: exec, options: CodexOptions{}, threadOptions: ThreadOptions{}}

	_, err := thread.Run(context.Background(), StringInput("parse error"))
	if err == nil {
		t.Fatal("expected error from invalid JSON")
	}
	if !strings.Contains(err.Error(), "failed to parse event") {
		t.Errorf("expected parse error, got %q", err.Error())
	}
}

func TestThread_RunStreamed_Err(t *testing.T) {
	exec, _ := newTestExecWithError([]string{
		threadStartedLine("thread-err"),
		turnStartedLine(),
	}, errors.New("process exited unexpectedly"))

	thread := &Thread{exec: exec, options: CodexOptions{}, threadOptions: ThreadOptions{}}

	streamed := thread.RunStreamed(context.Background(), StringInput("error test"))

	for range streamed.Events {
	}

	err := streamed.Err()
	if err == nil {
		t.Fatal("expected error from Err()")
	}
	if !strings.Contains(err.Error(), "process exited unexpectedly") {
		t.Errorf("expected 'process exited unexpectedly', got %q", err.Error())
	}
}

func TestThread_ResumeThread(t *testing.T) {
	exec, mock := newTestExec([]string{
		turnStartedLine(),
		itemCompletedLine(ThreadItem{ID: "msg-1", Type: ItemAgentMessage, Text: "Resumed!"}),
		turnCompletedLine(Usage{InputTokens: 5, OutputTokens: 1}),
	})

	thread := &Thread{
		exec:          exec,
		options:       CodexOptions{},
		id:            "existing-thread-id",
		threadOptions: ThreadOptions{Model: "o4-mini"},
	}

	if thread.ID() != "existing-thread-id" {
		t.Errorf("expected thread ID 'existing-thread-id', got %q", thread.ID())
	}

	turn, err := thread.Run(context.Background(), StringInput("continue"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if turn.FinalResponse != "Resumed!" {
		t.Errorf("expected 'Resumed!', got %q", turn.FinalResponse)
	}

	// Verify resume was passed in args.
	if len(mock.calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(mock.calls))
	}
	args := mock.calls[0].Args
	resumeFound := false
	for i, arg := range args {
		if arg == "resume" && i+1 < len(args) && args[i+1] == "existing-thread-id" {
			resumeFound = true
			break
		}
	}
	if !resumeFound {
		t.Errorf("expected 'resume existing-thread-id' in args, got %v", args)
	}
}

func TestThread_Run_PassesAllOptions(t *testing.T) {
	exec, mock := newTestExec([]string{
		threadStartedLine("t-opts"),
		turnStartedLine(),
		turnCompletedLine(Usage{}),
	})

	netEnabled := true
	webEnabled := false
	thread := &Thread{
		exec: exec,
		options: CodexOptions{
			BaseURL: "https://custom.api.com",
			APIKey:  "sk-test-key",
		},
		threadOptions: ThreadOptions{
			Model:                 "o3",
			SandboxMode:           SandboxReadOnly,
			WorkingDirectory:      "/home/user/project",
			SkipGitRepoCheck:      true,
			ModelReasoningEffort:  ReasoningHigh,
			NetworkAccessEnabled:  &netEnabled,
			WebSearchMode:         WebSearchLive,
			WebSearchEnabled:      &webEnabled,
			ApprovalPolicy:        ApprovalNever,
			AdditionalDirectories: []string{"/tmp/extra"},
		},
	}

	_, err := thread.Run(context.Background(), StringInput("options test"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(mock.calls))
	}
	call := mock.calls[0]
	args := call.Args

	// Verify model.
	if v := flagValue(args, "--model"); v != "o3" {
		t.Errorf("expected --model o3, got %q", v)
	}

	// Verify sandbox.
	if v := flagValue(args, "--sandbox"); v != "read-only" {
		t.Errorf("expected --sandbox read-only, got %q", v)
	}

	// Verify working directory.
	if v := flagValue(args, "--cd"); v != "/home/user/project" {
		t.Errorf("expected --cd /home/user/project, got %q", v)
	}

	// Verify skip git repo check.
	if !contains(args, "--skip-git-repo-check") {
		t.Error("expected --skip-git-repo-check in args")
	}

	// Verify additional directories.
	if !contains(args, "/tmp/extra") {
		t.Error("expected /tmp/extra in args")
	}

	// Verify env contains API key and base URL.
	env := call.Env
	baseURLFound := false
	apiKeyFound := false
	for _, e := range env {
		if strings.HasPrefix(e, "OPENAI_BASE_URL=") {
			baseURLFound = true
			if e != "OPENAI_BASE_URL=https://custom.api.com" {
				t.Errorf("expected OPENAI_BASE_URL=https://custom.api.com, got %q", e)
			}
		}
		if strings.HasPrefix(e, "CODEX_API_KEY=") {
			apiKeyFound = true
			if e != "CODEX_API_KEY=sk-test-key" {
				t.Errorf("expected CODEX_API_KEY=sk-test-key, got %q", e)
			}
		}
	}
	if !baseURLFound {
		t.Error("expected OPENAI_BASE_URL in env")
	}
	if !apiKeyFound {
		t.Error("expected CODEX_API_KEY in env")
	}

	// Verify stdin is the prompt.
	if call.Stdin != "options test" {
		t.Errorf("expected stdin 'options test', got %q", call.Stdin)
	}
}

func TestThread_Run_DoesNotDeadlockOnTurnFailed(t *testing.T) {
	exec := &codexExec{
		executablePath: "/usr/bin/codex",
		runner: &blockingUntilCanceledRunner{
			firstLine: turnFailedLine("something went wrong"),
		},
	}
	thread := &Thread{exec: exec, options: CodexOptions{}, threadOptions: ThreadOptions{}}

	done := make(chan error, 1)
	go func() {
		_, err := thread.Run(context.Background(), StringInput("fail"))
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected error from turn.failed")
		}
		if !strings.Contains(err.Error(), "something went wrong") {
			t.Fatalf("expected turn failure message, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("run timed out; possible deadlock after turn.failed")
	}
}

func TestThread_Run_DoesNotDeadlockOnParseError(t *testing.T) {
	exec := &codexExec{
		executablePath: "/usr/bin/codex",
		runner: &blockingUntilCanceledRunner{
			firstLine: "not-json",
		},
	}
	thread := &Thread{exec: exec, options: CodexOptions{}, threadOptions: ThreadOptions{}}

	done := make(chan error, 1)
	go func() {
		_, err := thread.Run(context.Background(), StringInput("parse"))
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected parse error")
		}
		if !strings.Contains(err.Error(), "failed to parse event") {
			t.Fatalf("expected parse error, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("run timed out; possible deadlock after parse error")
	}
}
