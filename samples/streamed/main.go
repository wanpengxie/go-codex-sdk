package main

import (
	"context"
	"fmt"
	"log"
	"time"

	codexsdk "github.com/wanpengxie/go-codex-sdk"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	client, err := codexsdk.New(codexsdk.CodexOptions{})
	if err != nil {
		log.Fatal(err)
	}

	thread := client.StartThread(codexsdk.ThreadOptions{
		Model:                "gpt-5.1-codex-mini",
		ModelReasoningEffort: codexsdk.ReasoningLow,
	})

	stream := thread.RunStreamed(ctx, codexsdk.StringInput("Reply with exactly: 42"))
	for event := range stream.Events {
		switch event.Type {
		case codexsdk.EventThreadStarted:
			fmt.Printf("thread started: %s\n", event.ThreadID)
		case codexsdk.EventItemCompleted:
			if event.Item != nil {
				fmt.Printf("item completed: %s\n", event.Item.Type)
			}
		case codexsdk.EventTurnCompleted:
			fmt.Printf("turn completed: usage=%+v\n", event.Usage)
		}
	}

	if err := stream.Err(); err != nil {
		log.Fatal(err)
	}
}
