package starknet

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDecodeFeltsRejectsNilAndNegativeValues(t *testing.T) {
	t.Run("nil length felt", func(t *testing.T) {
		_, err := DecodeFelts([]*big.Int{nil})
		require.Error(t, err)
	})

	t.Run("negative length felt", func(t *testing.T) {
		_, err := DecodeFelts([]*big.Int{big.NewInt(-1)})
		require.Error(t, err)
	})

	t.Run("nil payload felt", func(t *testing.T) {
		_, err := DecodeFelts([]*big.Int{big.NewInt(1), nil})
		require.Error(t, err)
	})

	t.Run("negative payload felt", func(t *testing.T) {
		_, err := DecodeFelts([]*big.Int{big.NewInt(1), big.NewInt(-1)})
		require.Error(t, err)
	})
}
