package deploy_test

import (
	"context"
	"testing"

	"github.com/soroworks/soroforge/internal/deploy"
	"github.com/soroworks/soroforge/internal/stellar"
	"github.com/soroworks/soroforge/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type countingUpsertStore struct {
	*store.MemoryStore
	upserts int
}

func (s *countingUpsertStore) UpsertContract(ctx context.Context, c store.Contract) (store.Contract, error) {
	s.upserts++
	return s.MemoryStore.UpsertContract(ctx, c)
}

func TestTrackUpsertsContractOnce(t *testing.T) {
	h := newHarness(t, harnessOptions{})
	cs := &countingUpsertStore{MemoryStore: h.store}
	useStore(t, h, cs)
	require.NoError(t, h.client.SetContractInstance(h.contractID, h.wasmHash))

	ctx := context.Background()
	res, err := h.svc.Track(ctx, deploy.TrackRequest{
		Alias:      "counter",
		ContractID: h.contractID,
	})
	require.NoError(t, err)
	assert.Equal(t, h.contractID, res.ContractID)
	assert.Equal(t, 1, cs.upserts, "Track should upsert the contract once via s.record")

	tracked, err := h.store.GetContract(ctx, "testnet", "counter")
	require.NoError(t, err)
	assert.Equal(t, h.contractID, tracked.ContractID)
}

func TestTrackDryRunSetsDryRunFlag(t *testing.T) {
	h := newHarness(t, harnessOptions{})
	ctx := context.Background()

	wasm := stellar.WasmHash([]byte("existing-contract"))
	require.NoError(t, h.client.SetContractInstance(h.contractID, wasm))

	result, err := h.svc.Track(ctx, deploy.TrackRequest{
		Alias:      "counter",
		ContractID: h.contractID,
		DryRun:     true,
	})
	require.NoError(t, err)
	assert.True(t, result.DryRun, "track --dry-run must report DryRun: true")
	assert.Nil(t, result.Deployment, "dry run must not record a deployment")

	_, err = h.store.GetContract(ctx, "testnet", "counter")
	assert.ErrorIs(t, err, store.ErrNotFound, "dry run must not track the contract")
}
