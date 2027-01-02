package main

import (
	"testing"

	helpers "github.com/npawelek/containers/tests"
)

func Test(t *testing.T) {
	image := helpers.GetTestImage("ghcr.io/npawelek/ci-runner:rolling")

	for name, command := range map[string][]string{
		"bash":        {"bash", "--version"},
		"curl":        {"curl", "--version"},
		"flate":       {"flate", "--version"},
		"flux-schema": {"flux-schema", "--version"},
		"git":         {"git", "--version"},
		"gitleaks":    {"gitleaks", "version"},
		"jq":          {"jq", "--version"},
		"node":        {"node", "--version"},
		"pre-commit":  {"pre-commit", "--version"},
		"shellcheck":  {"shellcheck", "--version"},
		"sops":        {"sops", "--version", "--disable-version-check"},
		"yq":          {"yq", "--version"},
	} {
		t.Run(name, func(t *testing.T) {
			helpers.RequireCommandSucceeds(t, image, nil, command[0], command[1:]...)
		})
	}

	// An unusable proxy proves that the hooks need no download
	t.Run("hooks", func(t *testing.T) {
		helpers.RequireCommandSucceeds(t, image, &helpers.ContainerConfig{
			Env: map[string]string{
				"HTTP_PROXY":  "http://127.0.0.1:9",
				"HTTPS_PROXY": "http://127.0.0.1:9",
				"http_proxy":  "http://127.0.0.1:9",
				"https_proxy": "http://127.0.0.1:9",
			},
		}, "bash", "-c",
			`set -e; test "$(id -u)" = 1001; cd "$(mktemp -d)"; git init -q; `+
				`printf -- '---\na: 1\n' > a.yaml; echo 'print(1)' > a.py; git add .; `+
				`pre-commit run --all-files --config /opt/pre-commit/config.yaml`)
	})
}
