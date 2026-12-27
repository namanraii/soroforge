package deploy

import (
	"context"
	"testing"

	"github.com/soroworks/soroforge/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveContractRefsDoesNotMutateInputArgs(t *testing.T) {
	s := &Service{}
	original := []config.Arg{
		{Type: config.ArgContract, ContractRef: "token"},
		{
			Type: config.ArgVec,
			Value: config.NewValue([]config.Arg{
				{Type: config.ArgContract, ContractRef: "token"},
			}),
		},
		{
			Type: config.ArgMap,
			Value: config.NewValue([]config.MapEntry{
				{
					Key:   config.Arg{Type: "symbol", Value: config.NewValue("tok")},
					Value: config.Arg{Type: config.ArgContract, ContractRef: "token"},
				},
			}),
		},
	}

	first, err := s.resolveContractRefs(context.Background(), "testnet", original, map[string]string{
		"token": "CTEST111",
	})
	require.NoError(t, err)
	assert.Equal(t, config.ArgAddress, first[0].Type)

	// Original slice must remain unmutated so a second deploy on another network
	// resolves fresh contract IDs instead of reusing the first network's address.
	assert.Equal(t, config.ArgContract, original[0].Type)
	assert.Equal(t, "token", original[0].ContractRef)

	second, err := s.resolveContractRefs(context.Background(), "mainnet", original, map[string]string{
		"token": "CMAIN222",
	})
	require.NoError(t, err)
	assert.Equal(t, config.ArgAddress, second[0].Type)

	var firstAddr, secondAddr string
	require.NoError(t, first[0].Value.Decode(&firstAddr))
	require.NoError(t, second[0].Value.Decode(&secondAddr))
	assert.Equal(t, "CTEST111", firstAddr)
	assert.Equal(t, "CMAIN222", secondAddr)

	var secondVec []config.Arg
	require.NoError(t, second[1].Value.Decode(&secondVec))
	var vecAddr string
	require.NoError(t, secondVec[0].Value.Decode(&vecAddr))
	assert.Equal(t, "CMAIN222", vecAddr)

	var secondMap []config.MapEntry
	require.NoError(t, second[2].Value.Decode(&secondMap))
	var mapAddr string
	require.NoError(t, secondMap[0].Value.Value.Decode(&mapAddr))
	assert.Equal(t, "CMAIN222", mapAddr)
}
