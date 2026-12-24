// Package deploy tests scripts/confirm.sh (`ARCHITECTURE.md` §6). Terminal cases run under util-linux script, which gives the child a
// pseudo-terminal; they skip when script is missing. The child environment is built explicitly, so CI is unset unless a case sets it.
package deploy

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var confirmScript, _ = filepath.Abs("../../../../scripts/confirm.sh")

type confirmCase struct {
	name     string
	terminal bool
	ci       string // empty means CI is unset
	input    string // typed at the terminal
	wantExit int
	wantText string
}

func runConfirm(t *testing.T, c confirmCase) (string, int) {
	t.Helper()
	var cmd *exec.Cmd
	if c.terminal {
		if _, err := exec.LookPath("script"); err != nil {
			t.Skip("script not available, terminal case not run:", err)
		}
		line := "sh '" + confirmScript + "' dev"
		cmd = exec.Command("script", "-qec", line, "/dev/null") //nolint:gosec // fixed tool, script path under test
		cmd.Stdin = strings.NewReader(c.input)
	} else {
		cmd = exec.Command("sh", confirmScript, "dev") //nolint:gosec // fixed script path under test
	}
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir()}
	if c.ci != "" {
		cmd.Env = append(cmd.Env, "CI="+c.ci)
	}
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(out), 0
}

// TestMakeDeploy_ConfirmsBeforeAnySSH runs the real `make deploy` without a terminal, with the fake ssh first on PATH:
// it guards the Makefile wiring of confirm.sh, which TestConfirm alone does not.
func TestMakeDeploy_ConfirmsBeforeAnySSH(t *testing.T) {
	makeBin, err := exec.LookPath("make")
	if err != nil {
		t.Skip("make not available:", err)
	}
	repo, _ := filepath.Abs("../../../..")
	// -i / MAKEFLAGS=i ignore recipe errors, so make exits 0 even when confirm.sh refuses (security finding F1):
	// those cases assert only that deploy.sh never ran.
	cases := []struct {
		env, ci   string
		flag      string // extra make flag
		makeflags string // MAKEFLAGS value, empty means unset
		wantExit  bool
		wantSSH   bool
	}{
		{env: "prod", wantExit: false},
		{env: "dev", wantExit: false},
		{env: "dev", ci: "true", wantExit: true, wantSSH: true},
		{env: "prod", flag: "-i", wantExit: true},
		{env: "prod", makeflags: "i", wantExit: true},
	}
	for _, c := range cases {
		t.Run(c.env+"/CI="+c.ci+"/flag="+c.flag+"/MAKEFLAGS="+c.makeflags, func(t *testing.T) {
			h := newHarness(t)
			args := []string{"-C", repo, "deploy", "ENV=" + c.env, "HOST=" + host, "SSH_USER=" + user,
				"ENV_FILE=" + h.env, "SECRETS_FILE=" + h.secrets, "KNOWN_HOSTS=" + h.known}
			if c.flag != "" {
				args = append([]string{c.flag}, args...)
			}
			cmd := exec.Command(makeBin, args...) //nolint:gosec // fixed tool and target
			cmd.Env = []string{"PATH=" + h.bin + ":" + os.Getenv("PATH"), "HOME=" + t.TempDir(),
				"FAKE_LOG=" + h.log, "FAKE_STDIN=" + h.stdin}
			if c.ci != "" {
				cmd.Env = append(cmd.Env, "CI="+c.ci)
			}
			if c.makeflags != "" {
				cmd.Env = append(cmd.Env, "MAKEFLAGS="+c.makeflags)
			}
			out, err := cmd.CombinedOutput()
			if !c.wantSSH && strings.Contains(string(out), "deploy: ") {
				t.Errorf("deploy.sh ran after the refusal:\n%s", out)
			}
			if (err == nil) != c.wantExit {
				t.Fatalf("make deploy err = %v, want success %v, output:\n%s", err, c.wantExit, out)
			}
			if calls := h.sshCalls(); (len(calls) > 0) != c.wantSSH {
				t.Fatalf("ssh calls = %q, want any %v, output:\n%s", calls, c.wantSSH, out)
			}
			if !c.wantSSH && !strings.Contains(string(out), "refusing to run '"+c.env+"'") {
				t.Errorf("output lacks the refusal:\n%s", out)
			}
		})
	}
}

func TestConfirm(t *testing.T) {
	cases := []confirmCase{
		{name: "terminal, correct word", terminal: true, input: "dev\n", wantExit: 0},
		{name: "terminal, wrong word", terminal: true, input: "prod\n", wantExit: 1, wantText: "'dev' was not typed"},
		{name: "terminal, empty answer", terminal: true, input: "\n", wantExit: 1, wantText: "'dev' was not typed"},
		{name: "no terminal, CI unset", wantExit: 1, wantText: "refusing"},
		{name: "no terminal, CI=true", ci: "true", wantExit: 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, code := runConfirm(t, c)
			if code != c.wantExit {
				t.Fatalf("exit = %d, want %d, output:\n%s", code, c.wantExit, out)
			}
			if c.wantText != "" && !strings.Contains(out, c.wantText) {
				t.Errorf("output lacks %q:\n%s", c.wantText, out)
			}
		})
	}
}
