package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The worker must have a browser tool to finish JavaScript login flows that the
// HTTP tools cannot; without it a converged SAML login is unreachable.
func TestWorkerToolsHasBrowser(t *testing.T) {
	ts := NewToolSet(nil, "")
	if !toolNameSet(ts.WorkerTools())["browser"] {
		t.Fatal("WorkerTools is missing the browser tool")
	}
	for _, tool := range ts.WorkerTools() {
		if tool.Name() != "browser" {
			continue
		}
		desc := tool.Description()
		for _, want := range []string{"#i0116", "#i0118", "ACS.aspx", "sso.jar"} {
			if !strings.Contains(desc, want) {
				t.Errorf("browser description missing %q", want)
			}
		}
		return
	}
}

// The browser tool only works if the worker image actually ships playwright-cli
// and Chromium on PATH at the pinned versions.
func TestWorkerImageShipsBrowser(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "Dockerfile.worker"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{
		`@playwright/cli@${PLAYWRIGHT_CLI_VERSION}`,
		`playwright@${PLAYWRIGHT_VERSION}`,
		"playwright install --with-deps chromium",
		"PLAYWRIGHT_BROWSERS_PATH",
		`ln -s "$chrome" /usr/local/bin/chromium`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Dockerfile.worker missing %q", want)
		}
	}
}
