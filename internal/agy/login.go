package agy

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

var (
	ErrLoginUnsupported = errors.New("agy does not offer browser sign-in over ACP")
	ErrLoginProcess     = errors.New("agy sign-in stopped unexpectedly")
)

const googleOAuth = "oauth-personal"

// Login delegates OAuth and session persistence to agy. The returned identity
// is usable only when agy's private trace also verified isolated storage.
func (c Client) Login(ctx context.Context, home string) (string, error) {
	if err := c.verifyStorage(ctx, home); err != nil {
		return "", err
	}

	pipe, listener, err := tracePipe()
	if err != nil {
		return "", ErrIsolation
	}
	traceCtx, stopTrace := context.WithCancel(ctx)
	defer stopTrace()
	defer listener.Close()
	traces := make(chan traceResult, 1)
	go readTrace(traceCtx, listener, traces, make(chan struct{}))

	commandCtx, stopCommand := context.WithCancel(ctx)
	defer stopCommand()
	cmd := exec.CommandContext(commandCtx, c.path, "acp", "--log-file", pipe)
	cmd.Dir = home
	cmd.Env = profileEnv(cmd.Environ(), home)
	cmd.WaitDelay = 2 * time.Second
	input, err := cmd.StdinPipe()
	if err != nil {
		return "", ErrLoginProcess
	}
	defer input.Close()
	output, childOutput, err := os.Pipe()
	if err != nil {
		return "", ErrLoginProcess
	}
	defer output.Close()
	cmd.Stdout = childOutput
	wait, err := startCommand(cmd)
	_ = childOutput.Close()
	if err != nil {
		return "", loginContextError(ctx, ErrLoginProcess)
	}
	exited := make(chan error, 1)
	go func() { exited <- wait() }()
	exchangeErr := authenticateACP(input, output)
	_ = input.Close() // ACP's stdio server exits on EOF after acknowledging authentication.
	if exchangeErr != nil {
		stopCommand()
		<-exited
		return "", loginContextError(ctx, exchangeErr)
	}
	shutdown, stopShutdown := context.WithTimeout(ctx, 3*time.Second)
	defer stopShutdown()
	select {
	case err := <-exited:
		if err != nil {
			return "", loginContextError(ctx, ErrLoginProcess)
		}
	case <-shutdown.Done():
		stopCommand()
		<-exited
		return "", loginContextError(ctx, ErrLoginProcess)
	}
	_ = listener.Close()
	// Closing the listener wakes Accept if this version never opened the pipe.
	select {
	case trace := <-traces:
		if trace.conflict {
			return "", ErrIsolation
		}
		return trace.verifiedIdentity(), loginContextError(ctx, nil)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func loginContextError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

type acpResponse struct {
	Version string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func authenticateACP(input io.Writer, output io.Reader) error {
	writer := json.NewEncoder(input)
	reader := bufio.NewScanner(output)
	reader.Buffer(make([]byte, 4096), 256<<10)
	call := func(id int, method string, params any) (json.RawMessage, error) {
		request := struct {
			Version string `json:"jsonrpc"`
			ID      int    `json:"id"`
			Method  string `json:"method"`
			Params  any    `json:"params"`
		}{"2.0", id, method, params}
		if writer.Encode(request) != nil {
			return nil, ErrLoginProcess
		}
		for reader.Scan() {
			var reply acpResponse
			if json.Unmarshal(reader.Bytes(), &reply) != nil || reply.Version != "2.0" {
				return nil, ErrLoginProcess
			}
			if reply.ID != id {
				continue
			}
			if reply.Error != nil {
				return nil, acpLoginError(reply.Error.Code, reply.Error.Message)
			}
			if reply.Result == nil {
				return nil, ErrLoginProcess
			}
			return reply.Result, nil
		}
		return nil, ErrLoginProcess
	}

	raw, err := call(1, "initialize", map[string]any{"protocolVersion": 1, "clientCapabilities": struct{}{}})
	if err != nil {
		return err
	}
	var init struct {
		Version int `json:"protocolVersion"`
		Methods []struct {
			ID string `json:"id"`
		} `json:"authMethods"`
	}
	if json.Unmarshal(raw, &init) != nil {
		return ErrLoginProcess
	}
	if init.Version == 1 {
		for _, method := range init.Methods {
			if method.ID == googleOAuth {
				_, err := call(2, "authenticate", map[string]string{"methodId": method.ID})
				return err
			}
		}
	}
	return ErrLoginUnsupported
}

func acpLoginError(code int, message string) error {
	message = strings.ToLower(message)
	switch {
	case code == -32800, strings.Contains(message, "cancel"), strings.Contains(message, "access_denied"), strings.Contains(message, "denied"):
		return context.Canceled
	case code == -32601:
		return ErrLoginUnsupported
	case strings.Contains(message, "deadline exceeded"), strings.Contains(message, "timed out"):
		return context.DeadlineExceeded
	case errors.Is(quotaFailure(message, false), ErrNetwork):
		return ErrNetwork
	default:
		return ErrAuthentication
	}
}
