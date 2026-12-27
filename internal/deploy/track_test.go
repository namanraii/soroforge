package deploy_test

import (
	"context"
	"testing"

	"github.com/soroworks/soroforge/internal/deploy"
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
