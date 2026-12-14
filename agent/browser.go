package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	actool "github.com/Autumn-27/norma/tool"
)

// browserShim is prepended to every browser command. It routes Chromium through
// the task's egress proxy (the worker exports HTTPS_PROXY), accepts the capture
// proxy's re-signed certificates, and disables Chromium's setuid sandbox (the
// worker image strips setuid bits and runs no-new-privileges).
const browserShim = `set -e
export PLAYWRIGHT_MCP_PROXY_SERVER="${HTTPS_PROXY:-}"
export PLAYWRIGHT_MCP_IGNORE_HTTPS_ERRORS=1
export PLAYWRIGHT_MCP_SANDBOX=false
`

const browserDesc = `Drive a real headless Chromium with playwright-cli inside the task worker. ` +
	`Use it for JavaScript-driven pages an HTTP client cannot finish, such as the Entra converged login ` +
	`(AADSTS50168 / BssoInterrupt) in a JICS->Entra SAML federation. ` +
	`argument is a playwright-cli command fragment (the leading "playwright-cli" is added): quote URLs that contain "&". ` +
	`Converged-login recipe: ` + "`open https://login.microsoftonline.com/`" + `, ` + "`snapshot`" + `, ` +
	"`fill #i0116 \"<user>\"` then `press Enter`, wait, `fill #i0118 \"<password>\"` then `press Enter`, " +
	`wait for the automatic SAML POST to land back on ACS.aspx, then ` + "`state-save /workspace/sso.jar`" + ` and ` +
	"`--raw cookie-list > /workspace/cookies.tsv`" + `. ` +
	`Output is the command's stdout and stderr; a non-zero exit is reported in the text. ` +
	`Persist anything needed after the session under /workspace (never /tmp).`

// browserTool exposes the worker image's pinned playwright-cli (Dockerfile.worker)
// so a worker can complete a JavaScript login and write the resulting session to
// the task directory, rather than only seeing the raw HTML an HTTP probe returns.
func (t *ToolSet) browserTool() actool.CoreTool {
	return writeToolTC("browser", browserDesc, obj(map[string]any{
		"command":    str(`playwright-cli command fragment, e.g. ` + "`open https://example.com`" + ` or ` + "`--raw cookie-list > /workspace/cookies.tsv`"),
		"timeout_ms": intp("optional; default 120000. Navigation and login flows need time."),
	}, "command"), func(ctx context.Context, in json.RawMessage, tc *actool.ToolContext) (actool.Result, error) {
		var a struct {
			Command   string `json:"command"`
			TimeoutMS int    `json:"timeout_ms"`
		}
		if err := json.Unmarshal(in, &a); err != nil {
			return actool.Errorf(err.Error()), nil
		}
		if strings.TrimSpace(a.Command) == "" {
			return actool.Errorf("command is required"), nil
		}
		if a.TimeoutMS <= 0 {
			a.TimeoutMS = 120000
		}
		script := browserShim + "exec playwright-cli " + a.Command
		workDir := ""
		if tc != nil {
			workDir = tc.WorkingDir
		}
		if SandboxRequired() {
			resp, err := ExecInSandbox(ctx, []string{"bash", "-c", script}, workDir, a.TimeoutMS, nil)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("browser command failed (sandbox): %v", err)), nil
			}
			return formatSandboxExecResult(resp, tc), nil
		}
		return runBrowserLocal(ctx, script, workDir, a.TimeoutMS)
	})
}

func runBrowserLocal(ctx context.Context, script, workDir string, timeoutMS int) (actool.Result, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMS)*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", "-c", script)
	if workDir != "" {
		cmd.Dir = workDir
	}
	out, err := cmd.CombinedOutput()
	text := strings.TrimRight(string(out), "\n")
	if err != nil {
		note := fmt.Sprintf("browser command exited: %v", err)
		if text == "" {
			return actool.Errorf(note), nil
		}
		return actool.Text(text + "\n" + note), nil
	}
	if text == "" {
		return actool.Text("ok (no output)"), nil
	}
	return actool.Text(text), nil
}
