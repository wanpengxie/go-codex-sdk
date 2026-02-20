// Package codexsdk provides a Go SDK for the OpenAI Codex CLI agent.
//
// It wraps the Codex CLI binary and communicates via stdin/stdout using JSONL events.
// The current transport uses `codex exec --experimental-json` (non-interactive exec mode).
//
// Basic usage (single turn):
//
//	client, err := codexsdk.New(codexsdk.CodexOptions{APIKey: "sk-..."})
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	thread := client.StartThread(codexsdk.ThreadOptions{
//	    Model: "o4-mini",
//	})
//
//	turn, err := thread.Run(ctx, codexsdk.StringInput("Fix the bug"))
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(turn.FinalResponse)
//
// Streamed usage:
//
//	streamed := thread.RunStreamed(ctx, codexsdk.StringInput("Diagnose and fix the failure"))
//	for event := range streamed.Events {
//	    if event.Type == codexsdk.EventItemCompleted && event.Item != nil {
//	        fmt.Printf("item completed: %s\n", event.Item.Type)
//	    }
//	}
//	if err := streamed.Err(); err != nil {
//	    log.Fatal(err)
//	}
//
// Resume a thread:
//
//	thread = client.ResumeThread("thread-id-from-previous-run", codexsdk.ThreadOptions{
//	    Model: "gpt-5.1-codex-mini",
//	})
//	_, err = thread.Run(ctx, codexsdk.StringInput("Continue from previous context"))
//
// Structured output:
//
//	schema := map[string]interface{}{
//	    "type": "object",
//	    "properties": map[string]interface{}{
//	        "summary": map[string]interface{}{"type": "string"},
//	    },
//	    "required":             []interface{}{"summary"},
//	    "additionalProperties": false,
//	}
//	turn, err = thread.Run(ctx, codexsdk.StringInput("Return JSON with summary"), codexsdk.TurnOptions{
//	    OutputSchema: schema,
//	})
package codexsdk
