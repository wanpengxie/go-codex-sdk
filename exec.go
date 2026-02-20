package codexsdk

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	internalOriginatorEnv = "CODEX_INTERNAL_ORIGINATOR_OVERRIDE"
)

var platformPackageByTarget = map[string]string{
	"x86_64-unknown-linux-musl":  "@openai/codex-linux-x64",
	"aarch64-unknown-linux-musl": "@openai/codex-linux-arm64",
	"x86_64-apple-darwin":        "@openai/codex-darwin-x64",
	"aarch64-apple-darwin":       "@openai/codex-darwin-arm64",
	"x86_64-pc-windows-msvc":     "@openai/codex-win32-x64",
	"aarch64-pc-windows-msvc":    "@openai/codex-win32-arm64",
}

// codexExecArgs holds all arguments for a single codex exec invocation.
type codexExecArgs struct {
	Input                 string
	BaseURL               string
	APIKey                string
	ThreadID              string
	Images                []string
	Model                 string
	SandboxMode           SandboxMode
	WorkingDirectory      string
	AdditionalDirectories []string
	SkipGitRepoCheck      bool
	OutputSchemaFile      string
	ModelReasoningEffort  ModelReasoningEffort
	NetworkAccessEnabled  *bool
	WebSearchMode         WebSearchMode
	WebSearchEnabled      *bool
	ApprovalPolicy        ApprovalMode
}

// processRunner abstracts subprocess execution for testing.
type processRunner interface {
	Run(ctx context.Context, path string, args []string, env []string, stdin string) (<-chan string, <-chan error)
}

// realRunner executes real OS processes.
type realRunner struct{}

func (r *realRunner) Run(ctx context.Context, execPath string, args []string, env []string, stdin string) (<-chan string, <-chan error) {
	lines := make(chan string, 64)
	errs := make(chan error, 1)

	go func() {
		defer close(lines)
		defer close(errs)

		cmd := exec.CommandContext(ctx, execPath, args...)
		cmd.Env = env

		stdinPipe, err := cmd.StdinPipe()
		if err != nil {
			errs <- fmt.Errorf("failed to get stdin pipe: %w", err)
			return
		}

		stdoutPipe, err := cmd.StdoutPipe()
		if err != nil {
			errs <- fmt.Errorf("failed to get stdout pipe: %w", err)
			return
		}

		var stderrBuf strings.Builder
		cmd.Stderr = &stderrBuf

		if err := cmd.Start(); err != nil {
			errs <- fmt.Errorf("failed to start codex: %w", err)
			return
		}

		// Write input to stdin and close.
		if _, err := io.WriteString(stdinPipe, stdin); err != nil {
			_ = stdinPipe.Close()
			_ = cmd.Wait()
			errs <- fmt.Errorf("failed to write stdin: %w", err)
			return
		}
		if err := stdinPipe.Close(); err != nil {
			_ = cmd.Wait()
			errs <- fmt.Errorf("failed to close stdin: %w", err)
			return
		}

		// Read stdout lines without Scanner's max-token limit.
		reader := bufio.NewReader(stdoutPipe)
		var readErr error
		for {
			line, err := reader.ReadString('\n')
			if len(line) > 0 {
				select {
				case lines <- trimLineEnding(line):
				case <-ctx.Done():
					readErr = ctx.Err()
				}
			}
			if readErr != nil {
				break
			}
			if err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				readErr = fmt.Errorf("failed reading codex stdout: %w", err)
				break
			}
		}

		if readErr != nil && !errors.Is(readErr, context.Canceled) && !errors.Is(readErr, context.DeadlineExceeded) {
			_ = cmd.Wait()
			errs <- readErr
			return
		}

		if err := cmd.Wait(); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				errs <- ctxErr
				return
			}
			errs <- formatProcessExitError(err, stderrBuf.String())
			return
		}

		if ctxErr := ctx.Err(); ctxErr != nil {
			errs <- ctxErr
		}
	}()

	return lines, errs
}

// codexExec manages the Codex CLI executable.
type codexExec struct {
	executablePath  string
	envOverride     map[string]string
	configOverrides CodexConfigObject
	runner          processRunner
}

// newCodexExec creates a new executor. If executablePath is empty, it searches PATH.
func newCodexExec(executablePath string, env map[string]string, configOverrides CodexConfigObject) (*codexExec, error) {
	if executablePath == "" {
		var err error
		executablePath, err = findCodexPath()
		if err != nil {
			return nil, err
		}
	}
	return &codexExec{
		executablePath:  executablePath,
		envOverride:     env,
		configOverrides: configOverrides,
		runner:          &realRunner{},
	}, nil
}

// buildCommandArgs constructs the CLI arguments. Order MUST match TS SDK exactly:
//  1. "exec", "--experimental-json"
//  2. config overrides from serializeConfigOverrides
//  3. --model, --sandbox, --cd, --add-dir, --skip-git-repo-check, --output-schema
//  4. --config model_reasoning_effort="..."
//  5. --config sandbox_workspace_write.network_access=...
//  6. --config web_search="..." (or based on webSearchEnabled)
//  7. --config approval_policy="..."
//  8. resume <threadId> (MUST come before --image)
//  9. --image flags
func (e *codexExec) buildCommandArgs(args codexExecArgs) ([]string, error) {
	cmdArgs := []string{"exec", "--experimental-json"}

	// Config overrides from CodexOptions.Config.
	if len(e.configOverrides) > 0 {
		overrides, err := serializeConfigOverrides(e.configOverrides)
		if err != nil {
			return nil, fmt.Errorf("failed to serialize config overrides: %w", err)
		}
		for _, override := range overrides {
			cmdArgs = append(cmdArgs, "--config", override)
		}
	}

	// Model.
	if args.Model != "" {
		cmdArgs = append(cmdArgs, "--model", args.Model)
	}

	// Sandbox mode.
	if args.SandboxMode != "" {
		cmdArgs = append(cmdArgs, "--sandbox", string(args.SandboxMode))
	}

	// Working directory.
	if args.WorkingDirectory != "" {
		cmdArgs = append(cmdArgs, "--cd", args.WorkingDirectory)
	}

	// Additional directories.
	for _, dir := range args.AdditionalDirectories {
		cmdArgs = append(cmdArgs, "--add-dir", dir)
	}

	// Skip git repo check.
	if args.SkipGitRepoCheck {
		cmdArgs = append(cmdArgs, "--skip-git-repo-check")
	}

	// Output schema.
	if args.OutputSchemaFile != "" {
		cmdArgs = append(cmdArgs, "--output-schema", args.OutputSchemaFile)
	}

	// Model reasoning effort.
	if args.ModelReasoningEffort != "" {
		cmdArgs = append(cmdArgs, "--config", fmt.Sprintf("model_reasoning_effort=%q", string(args.ModelReasoningEffort)))
	}

	// Network access.
	if args.NetworkAccessEnabled != nil {
		cmdArgs = append(cmdArgs, "--config", fmt.Sprintf("sandbox_workspace_write.network_access=%t", *args.NetworkAccessEnabled))
	}

	// Web search mode.
	if args.WebSearchMode != "" {
		cmdArgs = append(cmdArgs, "--config", fmt.Sprintf("web_search=%q", string(args.WebSearchMode)))
	} else if args.WebSearchEnabled != nil {
		if *args.WebSearchEnabled {
			cmdArgs = append(cmdArgs, "--config", `web_search="live"`)
		} else {
			cmdArgs = append(cmdArgs, "--config", `web_search="disabled"`)
		}
	}

	// Approval policy.
	if args.ApprovalPolicy != "" {
		cmdArgs = append(cmdArgs, "--config", fmt.Sprintf("approval_policy=%q", string(args.ApprovalPolicy)))
	}

	// Resume thread (MUST come before --image).
	if args.ThreadID != "" {
		cmdArgs = append(cmdArgs, "resume", args.ThreadID)
	}

	// Images (MUST come after resume).
	for _, image := range args.Images {
		cmdArgs = append(cmdArgs, "--image", image)
	}

	return cmdArgs, nil
}

// buildEnv constructs the environment for the child process.
func (e *codexExec) buildEnv(args codexExecArgs) []string {
	envMap := make(map[string]string)

	if e.envOverride != nil {
		// Use provided env only; do not inherit process env.
		for k, v := range e.envOverride {
			envMap[k] = v
		}
	} else {
		// Inherit process environment.
		for _, entry := range os.Environ() {
			if k, v, ok := strings.Cut(entry, "="); ok {
				envMap[k] = v
			}
		}
	}

	// Keep SDK behavior aligned with bare `codex exec` in this environment:
	// do not forward internal originator override to child processes.
	delete(envMap, internalOriginatorEnv)

	// Override base URL.
	if args.BaseURL != "" {
		envMap["OPENAI_BASE_URL"] = args.BaseURL
	}

	// Override API key.
	if args.APIKey != "" {
		envMap["CODEX_API_KEY"] = args.APIKey
	}

	// Convert to []string.
	result := make([]string, 0, len(envMap))
	for k, v := range envMap {
		result = append(result, k+"="+v)
	}
	return result
}

// run executes the codex CLI and returns channels for lines and errors.
func (e *codexExec) run(ctx context.Context, args codexExecArgs) (<-chan string, <-chan error) {
	cmdArgs, err := e.buildCommandArgs(args)
	if err != nil {
		errCh := make(chan error, 1)
		errCh <- err
		close(errCh)
		return nil, errCh
	}

	env := e.buildEnv(args)
	return e.runner.Run(ctx, e.executablePath, cmdArgs, env, args.Input)
}

func trimLineEnding(line string) string {
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")
	return line
}

func formatProcessExitError(err error, stderr string) error {
	if exitErr, ok := err.(*exec.ExitError); ok {
		return fmt.Errorf("codex exec exited with code %d: %s", exitErr.ExitCode(), stderr)
	}
	return fmt.Errorf("codex exec error: %w", err)
}

// findCodexPath locates the codex binary, preferring bundled npm binaries and
// then falling back to PATH.
func findCodexPath() (string, error) {
	if bundled, err := findBundledCodexPath(); err == nil {
		return bundled, nil
	}
	if p, err := exec.LookPath("codex"); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("unable to locate codex binary in bundled npm packages or PATH")
}

func findBundledCodexPath() (string, error) {
	targetTriple, err := platformTargetTriple(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return "", err
	}
	platformPackage, ok := platformPackageByTarget[targetTriple]
	if !ok {
		return "", fmt.Errorf("unsupported target triple: %s", targetTriple)
	}

	binaryName := "codex"
	if runtime.GOOS == "windows" {
		binaryName = "codex.exe"
	}

	for _, root := range searchRoots() {
		for dir := root; ; dir = filepath.Dir(dir) {
			candidate := filepath.Join(
				dir,
				"node_modules",
				filepath.FromSlash(platformPackage),
				"vendor",
				targetTriple,
				"codex",
				binaryName,
			)
			if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
				return candidate, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
	}
	return "", fmt.Errorf("bundled codex binary not found")
}

func platformTargetTriple(goos, goarch string) (string, error) {
	switch goos {
	case "linux", "android":
		switch goarch {
		case "amd64":
			return "x86_64-unknown-linux-musl", nil
		case "arm64":
			return "aarch64-unknown-linux-musl", nil
		}
	case "darwin":
		switch goarch {
		case "amd64":
			return "x86_64-apple-darwin", nil
		case "arm64":
			return "aarch64-apple-darwin", nil
		}
	case "windows":
		switch goarch {
		case "amd64":
			return "x86_64-pc-windows-msvc", nil
		case "arm64":
			return "aarch64-pc-windows-msvc", nil
		}
	}
	return "", fmt.Errorf("unsupported platform: %s (%s)", goos, goarch)
}

func searchRoots() []string {
	var roots []string
	if cwd, err := os.Getwd(); err == nil {
		roots = append(roots, cwd)
	}
	if exe, err := os.Executable(); err == nil {
		roots = append(roots, filepath.Dir(exe))
	}
	if len(roots) == 0 {
		return []string{"."}
	}

	seen := make(map[string]struct{}, len(roots))
	uniq := make([]string, 0, len(roots))
	for _, root := range roots {
		clean := filepath.Clean(root)
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		uniq = append(uniq, clean)
	}
	return uniq
}
