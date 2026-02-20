package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	codexsdk "github.com/wanpengxie/go-codex-sdk"
)

func main() {
	threadID := os.Getenv("CODEX_THREAD_ID")
	if threadID == "" {
		log.Fatal("set CODEX_THREAD_ID first")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	client, err := codexsdk.New(codexsdk.CodexOptions{})
	if err != nil {
		log.Fatal(err)
	}

	thread := client.ResumeThread(threadID, codexsdk.ThreadOptions{
		Model:                "gpt-5.1-codex-mini",
		ModelReasoningEffort: codexsdk.ReasoningLow,
	})

	turn, err := thread.Run(ctx, codexsdk.StringInput("Continue from previous context and reply with exactly: RESUMED"))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("thread=%s final=%q\n", thread.ID(), turn.FinalResponse)
}
