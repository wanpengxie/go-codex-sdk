package codexsdk

import (
	"context"
	"encoding/json"
)

// testProcessRunner records calls and returns preset JSONL lines.
// This is separate from mockRunner in exec_test.go to avoid name conflicts.
type testProcessRunner struct {
	calls []testProcessCall
	lines []string
	err   error
}

type testProcessCall struct {
	Path  string
	Args  []string
	Env   []string
	Stdin string
}

func (m *testProcessRunner) Run(_ context.Context, path string, args []string, env []string, stdin string) (<-chan string, <-chan error) {
	m.calls = append(m.calls, testProcessCall{Path: path, Args: args, Env: env, Stdin: stdin})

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

// jsonLine marshals a value to a JSON string.
func jsonLine(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// threadStartedLine produces a thread.started JSONL event line.
func threadStartedLine(threadID string) string {
	return jsonLine(ThreadEvent{Type: EventThreadStarted, ThreadID: threadID})
}

// turnStartedLine produces a turn.started JSONL event line.
func turnStartedLine() string {
	return jsonLine(ThreadEvent{Type: EventTurnStarted})
}

// itemCompletedLine produces an item.completed JSONL event line.
func itemCompletedLine(item ThreadItem) string {
	return jsonLine(ThreadEvent{Type: EventItemCompleted, Item: &item})
}

// turnCompletedLine produces a turn.completed JSONL event line with usage.
func turnCompletedLine(usage Usage) string {
	return jsonLine(ThreadEvent{Type: EventTurnCompleted, Usage: &usage})
}

// turnFailedLine produces a turn.failed JSONL event line.
func turnFailedLine(message string) string {
	return jsonLine(ThreadEvent{Type: EventTurnFailed, Error: &ThreadError{Message: message}})
}

// newTestExec creates a codexExec with a testProcessRunner preloaded with JSONL lines.
func newTestExec(lines []string) (*codexExec, *testProcessRunner) {
	mock := &testProcessRunner{lines: lines}
	return &codexExec{
		executablePath: "/usr/bin/codex",
		runner:         mock,
	}, mock
}

// newTestExecWithError creates a codexExec with a testProcessRunner that will return an error.
func newTestExecWithError(lines []string, err error) (*codexExec, *testProcessRunner) {
	mock := &testProcessRunner{lines: lines, err: err}
	return &codexExec{
		executablePath: "/usr/bin/codex",
		runner:         mock,
	}, mock
}
