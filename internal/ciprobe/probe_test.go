// Package ciprobe holds no production code. Its test records which
// credentials a `go test` process can reach inside the shared go-check job,
// the evidence for finding H2. It prints only whether each variable is set,
// never a value, and never requests a token.
package ciprobe

import (
	"fmt"
	"os"
	"testing"
)

func TestReachableCredentials(t *testing.T) {
	summary := os.Getenv("GITHUB_STEP_SUMMARY")
	if summary == "" {
		t.Skip("not running in GitHub Actions")
	}

	vars := []struct{ name, meaning string }{
		{"ACTIONS_ID_TOKEN_REQUEST_URL", "can request an OIDC token (sign as this repo)"},
		{"ACTIONS_ID_TOKEN_REQUEST_TOKEN", "bearer for that OIDC request"},
		{"ACTIONS_RUNTIME_TOKEN", "can call the Actions runtime (cache, artifacts)"},
		{"GITHUB_TOKEN", "repository token exported to the step"},
	}

	out := "### H2 probe: credentials visible to `go test`\n\n" +
		fmt.Sprintf("Workflow `%s`, event `%s`, ref `%s`\n\n", os.Getenv("GITHUB_WORKFLOW"), os.Getenv("GITHUB_EVENT_NAME"), os.Getenv("GITHUB_REF")) +
		"| Variable | Set | Means |\n|---|---|---|\n"
	for _, v := range vars {
		set := "no"
		if os.Getenv(v.name) != "" {
			set = "**yes**"
		}
		out += fmt.Sprintf("| `%s` | %s | %s |\n", v.name, set, v.meaning)
		t.Logf("%s set=%s", v.name, set)
	}

	f, err := os.OpenFile(summary, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("open step summary: %v", err)
	}
	if _, err := f.WriteString(out); err != nil {
		_ = f.Close()
		t.Fatalf("write step summary: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close step summary: %v", err)
	}
}
