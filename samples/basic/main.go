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

	turn, err := thread.Run(ctx, codexsdk.StringInput("Reply with exactly: OK"))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("thread=%s final=%q\n", thread.ID(), turn.FinalResponse)
}
