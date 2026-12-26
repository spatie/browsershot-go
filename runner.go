package browsershot

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed bin/browser.cjs
var browserScript []byte

func (b *Browsershot) run(ctx context.Context, command Command) (Result, error) {
	dir, err := os.MkdirTemp(b.tempPath, "browsershot-runner-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(dir)
	bin := b.bin
	if bin == "" {
		bin = filepath.Join(dir, "browser.cjs")
		if err := os.WriteFile(bin, browserScript, 0600); err != nil {
			return Result{}, err
		}
	}
	payload, err := json.Marshal(command)
	if err != nil {
		return Result{}, err
	}
	argument := "-"
	if b.writeOptions {
		path := filepath.Join(dir, "command.json")
		if err := os.WriteFile(path, payload, 0600); err != nil {
			return Result{}, err
		}
		path = filepath.ToSlash(path)
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		argument = "-f " + (&url.URL{Scheme: "file", Path: path}).String()
	}
	node := b.node
	if node == "" {
		node = "node"
	}
	if b.includePath != "" {
		node, err = executableOnPath(node, os.ExpandEnv(b.includePath))
		if err != nil {
			return Result{}, err
		}
	}
	cmd := exec.CommandContext(ctx, node, bin, argument)
	if !b.writeOptions {
		cmd.Stdin = bytes.NewReader(payload)
	}
	cmd.Env = os.Environ()
	if b.includePath != "" {
		cmd.Env = append(cmd.Env, "PATH="+os.ExpandEnv(b.includePath))
	}
	modulePath := b.modulePath
	if modulePath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return Result{}, err
		}
		modulePath = filepath.Join(cwd, "node_modules")
		npm := b.npm
		if npm == "" {
			npm = "npm"
		}
		if b.includePath != "" {
			if resolved, err := executableOnPath(npm, os.ExpandEnv(b.includePath)); err == nil {
				npm = resolved
			}
		}
		root := exec.CommandContext(ctx, npm, "root", "-g")
		root.Env = cmd.Env
		if global, err := root.Output(); err == nil {
			modulePath += string(os.PathListSeparator) + strings.TrimSpace(string(global))
		}
		if inherited := os.Getenv("NODE_PATH"); inherited != "" {
			modulePath += string(os.PathListSeparator) + inherited
		}
	}
	cmd.Env = append(cmd.Env, "NODE_PATH="+modulePath)
	for key, value := range b.nodeEnv {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	// Give the runner time to close Chrome before forcibly terminating a canceled process.
	cmd.Cancel = func() error {
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	cmd.WaitDelay = 3 * time.Second
	err = cmd.Run()
	var result Result
	decodeErr := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &result)
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return result, fmt.Errorf("launch browser: %w", err)
		}
		kind := error(err)
		switch exit.ExitCode() {
		case 2:
			kind = ErrElementNotFound
		case 3:
			kind = ErrUnsuccessfulResponse
		case 4:
			kind = ErrRemoteConnection
		}
		return result, &BrowserError{Kind: kind, ExitCode: exit.ExitCode(), Message: strings.TrimSpace(stderr.String())}
	}
	if decodeErr != nil {
		return result, fmt.Errorf("decode browser output: %w", decodeErr)
	}
	return result, nil
}

func executableOnPath(name, path string) (string, error) {
	if filepath.IsAbs(name) || strings.ContainsAny(name, `/\`) {
		return exec.LookPath(name)
	}
	for _, dir := range filepath.SplitList(path) {
		if found, err := exec.LookPath(filepath.Join(dir, name)); err == nil {
			return filepath.Abs(found)
		}
	}
	return "", fmt.Errorf("%s: %w", name, exec.ErrNotFound)
}
