package codexsdk

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// Turn is the result of a completed turn.
type Turn struct {
	Items         []ThreadItem
	FinalResponse string
	Usage         *Usage
}

// StreamedTurn is the result of a streamed turn.
type StreamedTurn struct {
	// Events is a channel that receives ThreadEvent values as they arrive.
	// The channel is closed when the stream ends.
	Events <-chan ThreadEvent
	// Err returns the error (if any) that occurred during streaming.
	// It should be called after the Events channel is closed (after the for-range loop).
	Err func() error
}

// Thread represents a conversation thread with the Codex agent.
type Thread struct {
	exec          *codexExec
	options       CodexOptions
	id            string
	threadOptions ThreadOptions
}

// ID returns the thread identifier. It is populated after the first turn starts.
func (t *Thread) ID() string {
	return t.id
}

// Run sends input to the agent and waits for the turn to complete.
// It collects all completed items and returns them along with the final response.
func (t *Thread) Run(ctx context.Context, input Input, opts ...TurnOptions) (*Turn, error) {
	var turnOpts TurnOptions
	if len(opts) > 0 {
		turnOpts = opts[0]
	}

	schemaPath, cleanup, err := createOutputSchemaFile(turnOpts.OutputSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to create output schema file: %w", err)
	}
	defer cleanup()

	prompt, images := normalizeInput(input)

	args := codexExecArgs{
		Input:                 prompt,
		BaseURL:               t.options.BaseURL,
		APIKey:                t.options.APIKey,
		ThreadID:              t.id,
		Images:                images,
		Model:                 t.threadOptions.Model,
		SandboxMode:           t.threadOptions.SandboxMode,
		WorkingDirectory:      t.threadOptions.WorkingDirectory,
		SkipGitRepoCheck:      t.threadOptions.SkipGitRepoCheck,
		OutputSchemaFile:      schemaPath,
		ModelReasoningEffort:  t.threadOptions.ModelReasoningEffort,
		NetworkAccessEnabled:  t.threadOptions.NetworkAccessEnabled,
		WebSearchMode:         t.threadOptions.WebSearchMode,
		WebSearchEnabled:      t.threadOptions.WebSearchEnabled,
		ApprovalPolicy:        t.threadOptions.ApprovalPolicy,
		AdditionalDirectories: t.threadOptions.AdditionalDirectories,
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	lines, errs := t.exec.run(runCtx, args)
	if lines == nil {
		if err := firstNonNilError(errs); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("codex exec failed before producing output")
	}

	var items []ThreadItem
	var finalResponse string
	var usage *Usage
	var turnFailure *ThreadError
	var parseErr error

	for line := range lines {
		var event ThreadEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			parseErr = fmt.Errorf("failed to parse event: %s: %w", line, err)
			cancel()
			break
		}

		if event.Type == EventThreadStarted {
			t.id = event.ThreadID
		}

		if event.Type == EventItemCompleted && event.Item != nil {
			if event.Item.Type == ItemAgentMessage {
				finalResponse = event.Item.Text
			}
			items = append(items, *event.Item)
		}

		if event.Type == EventTurnCompleted && event.Usage != nil {
			usage = event.Usage
		}

		if event.Type == EventTurnFailed {
			turnFailure = event.Error
			cancel()
			break
		}
	}

	if execErr := firstNonNilError(errs); execErr != nil {
		if parseErr == nil && turnFailure == nil {
			return nil, execErr
		}
	}

	if parseErr != nil {
		return nil, parseErr
	}

	if turnFailure != nil {
		if turnFailure.Message != "" {
			return nil, fmt.Errorf("%s", turnFailure.Message)
		}
		return nil, fmt.Errorf("turn failed")
	}

	return &Turn{
		Items:         items,
		FinalResponse: finalResponse,
		Usage:         usage,
	}, nil
}

// RunStreamed sends input to the agent and returns a StreamedTurn with events
// delivered via a channel.
func (t *Thread) RunStreamed(ctx context.Context, input Input, opts ...TurnOptions) *StreamedTurn {
	var turnOpts TurnOptions
	if len(opts) > 0 {
		turnOpts = opts[0]
	}

	events := make(chan ThreadEvent, 64)
	done := make(chan struct{})
	var errMu sync.Mutex
	var streamErr error

	setStreamErr := func(err error) {
		if err == nil {
			return
		}
		errMu.Lock()
		if streamErr == nil {
			streamErr = err
		}
		errMu.Unlock()
	}

	go func() {
		defer close(events)
		defer close(done)

		runCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		schemaPath, cleanup, err := createOutputSchemaFile(turnOpts.OutputSchema)
		if err != nil {
			setStreamErr(fmt.Errorf("failed to create output schema file: %w", err))
			return
		}
		defer cleanup()

		prompt, images := normalizeInput(input)

		args := codexExecArgs{
			Input:                 prompt,
			BaseURL:               t.options.BaseURL,
			APIKey:                t.options.APIKey,
			ThreadID:              t.id,
			Images:                images,
			Model:                 t.threadOptions.Model,
			SandboxMode:           t.threadOptions.SandboxMode,
			WorkingDirectory:      t.threadOptions.WorkingDirectory,
			SkipGitRepoCheck:      t.threadOptions.SkipGitRepoCheck,
			OutputSchemaFile:      schemaPath,
			ModelReasoningEffort:  t.threadOptions.ModelReasoningEffort,
			NetworkAccessEnabled:  t.threadOptions.NetworkAccessEnabled,
			WebSearchMode:         t.threadOptions.WebSearchMode,
			WebSearchEnabled:      t.threadOptions.WebSearchEnabled,
			ApprovalPolicy:        t.threadOptions.ApprovalPolicy,
			AdditionalDirectories: t.threadOptions.AdditionalDirectories,
		}

		lines, errs := t.exec.run(runCtx, args)
		if lines == nil {
			setStreamErr(firstNonNilError(errs))
			return
		}

	emitLoop:
		for line := range lines {
			var event ThreadEvent
			if err := json.Unmarshal([]byte(line), &event); err != nil {
				setStreamErr(fmt.Errorf("failed to parse event: %s: %w", line, err))
				cancel()
				break
			}

			if event.Type == EventThreadStarted {
				t.id = event.ThreadID
			}

			select {
			case events <- event:
			case <-runCtx.Done():
				break emitLoop
			}
		}

		setStreamErr(firstNonNilError(errs))
	}()

	return &StreamedTurn{
		Events: events,
		Err: func() error {
			<-done
			errMu.Lock()
			defer errMu.Unlock()
			return streamErr
		},
	}
}

func firstNonNilError(errs <-chan error) error {
	var first error
	for err := range errs {
		if err != nil && first == nil {
			first = err
		}
	}
	return first
}
