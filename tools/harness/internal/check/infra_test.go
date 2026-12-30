package check

import (
	"strconv"
	"strings"
	"testing"
)

// validBaseCompose holds the reviewed socket-proxy and the socket network, as in infra/compose/compose.yaml.
var validBaseCompose = func() string {
	cmd := make([]string, len(socketProxyCommand))
	for i, c := range socketProxyCommand {
		cmd[i] = strconv.Quote(c.(string))
	}
	return `services:
  traefik:
    image: traefik@sha256:abc
    networks: [edge, socket]
  socket-proxy:
    image: wollomatic/socket-proxy:1.14.0@sha256:abc
    command: [` + strings.Join(cmd, ", ") + `]
    volumes: ["/var/run/docker.sock:/var/run/docker.sock:ro"]
    networks: [socket]
    read_only: true
networks:
  edge: {}
  socket:
    internal: true
`
}()

// compose-socket-proxy reads keys as written, so every way to copy, merge, rename or re-attach must be refused.
func TestSocketProxyRule(t *testing.T) {
	const frag = "services/core/compose.yaml"
	cases := []struct {
		name  string
		file  string
		base  func(string) string // edits validBaseCompose
		extra string              // written to file
		want  []string            // expected problem substrings, in order
	}{
		{name: "reviewed configuration", want: nil},
		{name: "allow-list widened", base: func(s string) string { return strings.Replace(s, "-allowfrom=traefik", "-allowfrom=0.0.0.0/0", 1) }, want: []string{"command differs"}},
		{name: "command as a string", base: func(s string) string {
			return strings.Replace(s, "    command: [", "    command: \"-allowPOST=.*\"\n    x: [", 1)
		}, want: []string{`sets "x"`, "command differs"}},
		{name: "entrypoint and env_file", base: func(s string) string {
			return strings.Replace(s, "    read_only: true\n", "    read_only: true\n    entrypoint: [/socket-proxy, -allowPOST=.*]\n    env_file: sp.env\n", 1)
		}, want: []string{`sets "entrypoint"`, `sets "env_file"`}},
		{name: "proxy on another network", base: func(s string) string { return strings.Replace(s, "networks: [socket]", "networks: [socket, edge]", 1) }, want: []string{"exactly [socket]"}},
		{name: "other proxy image", base: func(s string) string { return strings.Replace(s, "wollomatic/socket-proxy:1.14.0", "evil/proxy:1", 1) }, want: []string{"is not the reviewed"}},
		{name: "proxy version bumped", base: func(s string) string { return strings.Replace(s, ":1.14.0@", ":1.0.0@", 1) }, want: []string{"is not the reviewed"}},
		{name: "socket network not internal", base: func(s string) string { return strings.Replace(s, "internal: true", "internal: false", 1) }, want: []string{"not internal"}},
		{name: "overlay overrides the proxy", file: "infra/compose/compose.deploy.yaml", extra: "services:\n  socket-proxy:\n    entrypoint: [x]\n", want: []string{"outside"}},
		{name: "extends clones the proxy", file: frag, extra: "services:\n  evil:\n    extends: {file: infra/compose/compose.yaml, service: socket-proxy}\n", want: []string{"uses extends"}},
		{name: "include", file: frag, extra: "include: [infra/compose/x.yml]\nservices: {}\n", want: []string{"include"}},
		{name: "socket network under another key", file: frag, extra: "networks:\n  sock2:\n    name: harness-engineering_socket\n    external: true\n", want: []string{"sets name", "is external"}},
		{name: "socket network redefined", file: frag, extra: "networks:\n  socket:\n    internal: true\n", want: []string{"socket network is defined outside"}},
		{name: "fragment defines traefik", file: frag, extra: "services:\n  traefik:\n    image: x@sha256:abc\n", want: []string{"defines traefik"}},
		{name: "joins socket", file: frag, extra: "services:\n  core:\n    networks: [edge, socket]\n", want: []string{"joins the socket network"}},
		{name: "joins socket with an alias", file: frag, extra: "services:\n  core:\n    networks:\n      socket:\n        aliases: [traefik]\n", want: []string{"joins the socket network"}},
		{name: "shares namespaces", file: frag, extra: "services:\n  core:\n    network_mode: service:traefik\n    pid: service:socket-proxy\n    ipc: container:abc\n", want: []string{"network_mode", "pid", "ipc"}},
		{name: "similar service name is fine", file: frag, extra: "services:\n  core:\n    network_mode: service:traefik-forward-auth\n    pid: host\n", want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := validRepo(t)
			base := validBaseCompose
			if tc.base != nil {
				base = tc.base(base)
			}
			write(t, root, baseCompose, base)
			if tc.file != "" {
				write(t, root, tc.file, tc.extra)
			}
			_, vs := Run(root)
			var got []Violation
			for _, v := range vs {
				if v.Rule == "compose-socket-proxy" {
					got = append(got, v)
				}
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %d compose-socket-proxy violations, want %d: %v", len(got), len(tc.want), got)
			}
			for i, v := range got {
				if !strings.Contains(v.Problem, tc.want[i]) {
					t.Errorf("violation %d = %q, want it to contain %q", i, v.Problem, tc.want[i])
				}
			}
		})
	}
}

// The infra rules must accept the files the templates and infra/ are meant to contain.
func TestInfraRulesAcceptValidFiles(t *testing.T) {
	root := validRepo(t)
	sha := strings.Repeat("a", 40)
	write(t, root, "infra/compose/base.yaml", `services:
  traefik:
    image: traefik:v3.1@sha256:abc
    ports: ["80:80"]
  db:
    image: ${IMAGE_DB:-postgres:17}
    labels: ["traefik.enable=false", "x.loadbalancer.server.port=8080"]
    unknown_future_key: ok
`)
	write(t, root, baseCompose, validBaseCompose)
	write(t, root, "templates/go-service/Dockerfile", validDockerfile)
	write(t, root, ".github/workflows/ci.yml", "permissions:\n  contents: read\njobs:\n  test:\n    uses: ./.github/workflows/local.yml\n    steps:\n      - uses: actions/checkout@"+sha+"\n      - uses: docker://alpine:3.20\n        env:\n          V: ${{ github.sha }}\n        run: echo \"$V\"\n")
	_, vs := Run(root)
	for _, v := range vs {
		t.Errorf("unexpected violation: %s", v)
	}
}

// Only the final stage ships, so USER and HEALTHCHECK count only there.
func TestDockerfileProblems_FinalStageOnly(t *testing.T) {
	const pinned = "golang:1.26-alpine@sha256:abc"
	cases := []struct {
		name string
		data string
		want []string // expected problem substrings, one per violation
	}{
		{"final stage complete", "FROM " + pinned + " AS build\nRUN go build\nFROM scratch\nUSER 65532:65532\nHEALTHCHECK CMD [\"/s\"]\n", nil},
		{"USER only in builder", "FROM " + pinned + " AS build\nUSER 65532\nHEALTHCHECK CMD [\"/s\"]\nFROM scratch\nCOPY --from=build /s /s\n", []string{"no non-root USER", "no HEALTHCHECK"}},
		{"HEALTHCHECK only in builder", "FROM " + pinned + " AS build\nHEALTHCHECK CMD [\"/s\"]\nFROM scratch\nUSER 65532\n", []string{"no HEALTHCHECK"}},
		{"HEALTHCHECK NONE in final stage", "FROM scratch\nUSER 65532\nHEALTHCHECK CMD [\"/s\"]\nHEALTHCHECK none\n", []string{"no HEALTHCHECK"}},
		{"HEALTHCHECK NONE overrides a check in the same stage", "FROM scratch\nUSER 65532\nHEALTHCHECK NONE\n", []string{"no HEALTHCHECK"}},
		{"HEALTHCHECK re-enabled after NONE", "FROM scratch\nUSER 65532\nHEALTHCHECK NONE\nHEALTHCHECK CMD [\"/s\"]\n", nil},
		{"final stage stays root", "FROM scratch\nUSER root\nHEALTHCHECK CMD [\"/s\"]\n", []string{"no non-root USER"}},
		{"numeric root with group", "FROM scratch\nUSER 0:0\nHEALTHCHECK CMD [\"/s\"]\n", []string{"no non-root USER"}},
		{"empty USER", "FROM scratch\nUSER \nHEALTHCHECK CMD [\"/s\"]\n", []string{"no non-root USER"}},
		{"unpinned base and alias reference", "FROM alpine AS base\nFROM base\nUSER 1\nHEALTHCHECK CMD [\"/s\"]\n", []string{"base image \"alpine\""}},
		{"platform flag and continuation", "FROM --platform=$BUILDPLATFORM \\\n  " + pinned + " AS Build\nFROM build\nUSER 1\nHEALTHCHECK CMD [\"/s\"]\n", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := dockerfileProblems("x/Dockerfile", []byte(tc.data))
			if len(got) != len(tc.want) {
				t.Fatalf("got %d violations, want %d: %v", len(got), len(tc.want), got)
			}
			for i, v := range got {
				if !strings.Contains(v.Problem, tc.want[i]) {
					t.Errorf("violation %d = %q, want it to contain %q", i, v.Problem, tc.want[i])
				}
			}
		})
	}
}
