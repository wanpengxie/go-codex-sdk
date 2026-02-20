# go-codex-sdk

Go SDK for the Codex CLI.

Current implementation wraps `codex exec --experimental-json` (non-interactive exec mode) and parses JSONL events from stdout.

## Install

```bash
go get github.com/wanpengxie/go-codex-sdk
```

## Quickstart

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    codexsdk "github.com/wanpengxie/go-codex-sdk"
)

func main() {
    client, err := codexsdk.New(codexsdk.CodexOptions{})
    if err != nil {
        log.Fatal(err)
    }

    thread := client.StartThread(codexsdk.ThreadOptions{
        Model:                "gpt-5.1-codex-mini",
        ModelReasoningEffort: codexsdk.ReasoningLow,
    })

    ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
    defer cancel()

    turn, err := thread.Run(ctx, codexsdk.StringInput("Reply with exactly: OK"))
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(turn.FinalResponse)
}
```

## Examples

- `samples/basic/main.go`: single turn execution
- `samples/streamed/main.go`: streamed event handling
- `samples/resume/main.go`: resume by `CODEX_THREAD_ID`
- `samples/structured_output/main.go`: output schema usage

## Test

```bash
go test ./...
```
