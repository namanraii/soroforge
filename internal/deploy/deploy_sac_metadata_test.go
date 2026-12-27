package deploy_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/soroworks/soroforge/internal/deploy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeploySACRecordsGitCIMetadataAndFee(t *testing.T) {
	h := newHarness(t, harnessOptions{configBody: `
version: 1
default_network: testnet
networks:
  testnet:
    rpc_url: https://rpc.example.org
    passphrase: "Test SDF Network ; September 2015"
contracts:
  xlm:
    asset: native
`})

	confirmedFee := int64(31415)
	h.client.AwaitResponse.FeeCharged = &confirmedFee

	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_SERVER_URL", "https://github.com")
	t.Setenv("GITHUB_REPOSITORY", "soroworks/soroforge")
	t.Setenv("GITHUB_RUN_ID", "55800")

	dir := h.cfg.Dir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	runGit("init", "-q")
	runGit("config", "user.email", "test@example.org")
	runGit("config", "user.name", "Test")
	f := filepath.Join(dir, "tracked.txt")
	require.NoError(t, os.WriteFile(f, []byte("v1"), 0o600))
	runGit("add", "tracked.txt")
	runGit("commit", "-qm", "initial")
	require.NoError(t, os.WriteFile(f, []byte("v2"), 0o600))

	result, err := h.svc.Deploy(context.Background(), deploy.DeployRequest{
		Alias: "xlm",
		Notes: "sac-meta",
	})
	require.NoError(t, err)
	require.NotNil(t, result.Deployment)

	require.NotNil(t, result.Deployment.FeeCharged)
	assert.Equal(t, confirmedFee, *result.Deployment.FeeCharged)
	assert.Equal(t, "https://github.com/soroworks/soroforge/actions/runs/55800", result.Deployment.CIRunURL)
	assert.Len(t, result.Deployment.GitCommit, 40)
	assert.True(t, result.Deployment.Dirty)
}
