package main

import (
	"context"
	"fmt"
	"log"
	"time"

	codexsdk "github.com/wanpengxie/go-codex-sdk"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	client, err := codexsdk.New(codexsdk.CodexOptions{})
	if err != nil {
		log.Fatal(err)
	}

	thread := client.StartThread(codexsdk.ThreadOptions{
		Model:                "gpt-5.1-codex-mini",
		ModelReasoningEffort: codexsdk.ReasoningLow,
	})

	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"summary": map[string]interface{}{"type": "string"},
			"status": map[string]interface{}{
				"type": "string",
				"enum": []interface{}{"ok", "action_required"},
			},
		},
		"required":             []interface{}{"summary", "status"},
		"additionalProperties": false,
	}

	turn, err := thread.Run(ctx, codexsdk.StringInput("Return JSON with fields: summary and status"), codexsdk.TurnOptions{
		OutputSchema: schema,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(turn.FinalResponse)
}
