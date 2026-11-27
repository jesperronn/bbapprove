package bitbucket

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"strconv"
	"strings"
)

const noTokenMsg = "No token: set BBAPPROVE_TOKEN, or BBAPPROVE_TOKEN_NAME to a 1Password item with a token or credential field."

// AuthToken returns the API token: BBAPPROVE_TOKEN when set, else the 1Password item named by
// BBAPPROVE_TOKEN_NAME (field `token`, then `credential`) read with the `op` CLI. A dim notice goes to stderr
// before op runs, because op may wait for the user to unlock 1Password; its wording and the failure line match
// op_fetch in adapters/bitbucket (the characterization suite pins both). It needs no base URL.
func AuthToken(ctx context.Context, env Env, stderr io.Writer) (string, error) {
	token := env.Token
	if token == "" && env.TokenName != "" {
		const hint = "; or set BBAPPROVE_TOKEN"
		op, err := env.lookPath("op")
		if err != nil {
			io.WriteString(stderr, "Could not fetch "+env.TokenName+" from 1Password: op (1Password CLI) not found"+hint+"\n")
			return "", failf("%s", noTokenMsg)
		}
		dim, reset := "", ""
		if env.NoColor == "" && (env.StderrIsTTY || env.ForceColor != "") {
			dim, reset = "\x1b[90m", "\x1b[0m"
		}
		io.WriteString(stderr, dim+"Waiting for 1Password: op item get "+env.TokenName+" --fields label=token..."+reset+"\n")
		status := 1
		for _, field := range []string{"token", "credential"} {
			out, err := env.runOp(ctx, op, []string{"item", "get", env.TokenName, "--fields", "label=" + field, "--reveal"})
			status = 1
			if err != nil {
				out = ""
				var exitErr *exec.ExitError
				if errors.As(err, &exitErr) {
					status = exitErr.ExitCode()
				}
			}
			if token = strings.TrimRight(out, "\n"); token != "" {
				break
			}
		}
		if token == "" {
			io.WriteString(stderr, "Could not fetch "+env.TokenName+" from 1Password (exit "+strconv.Itoa(status)+")"+hint+"\n")
		}
	}
	if token == "" {
		return "", failf("%s", noTokenMsg)
	}
	return token, nil
}
