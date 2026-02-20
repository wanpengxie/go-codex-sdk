package codexsdk

// Codex is the main entry point for interacting with the Codex agent.
type Codex struct {
	exec    *codexExec
	options CodexOptions
}

// New creates a new Codex client with the given options.
func New(options CodexOptions) (*Codex, error) {
	e, err := newCodexExec(options.CodexPathOverride, options.Env, options.Config)
	if err != nil {
		return nil, err
	}
	return &Codex{exec: e, options: options}, nil
}

// StartThread starts a new conversation thread.
func (c *Codex) StartThread(options ThreadOptions) *Thread {
	return &Thread{
		exec:          c.exec,
		options:       c.options,
		threadOptions: options,
	}
}

// ResumeThread resumes a previously started thread by its ID.
func (c *Codex) ResumeThread(id string, options ThreadOptions) *Thread {
	return &Thread{
		exec:          c.exec,
		options:       c.options,
		id:            id,
		threadOptions: options,
	}
}
