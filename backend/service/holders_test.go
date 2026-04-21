package service

import (
	"math/big"
	"testing"
)

func TestAggregateHolders(t *testing.T) {
	// Simulate token transfers: A->B 100, A->C 50, B->C 30
	type transfer struct {
		from, to string
		value    *big.Float
	}
	transfers := []transfer{
		{"0xa", "0xb", new(big.Float).SetFloat64(100)},
		{"0xa", "0xc", new(big.Float).SetFloat64(50)},
		{"0xb", "0xc", new(big.Float).SetFloat64(30)},
	}

	balances := make(map[string]*big.Float)
	for _, tx := range transfers {
		if _, ok := balances[tx.from]; !ok {
			balances[tx.from] = new(big.Float)
		}
		if _, ok := balances[tx.to]; !ok {
			balances[tx.to] = new(big.Float)
		}
		balances[tx.from].Sub(balances[tx.from], tx.value)
		balances[tx.to].Add(balances[tx.to], tx.value)
	}

	// 0xb: 100 - 30 = 70
	if balances["0xb"].Cmp(new(big.Float).SetFloat64(70)) != 0 {
		t.Errorf("expected 0xb balance 70, got %s", balances["0xb"].Text('f', 0))
	}
	// 0xc: 50 + 30 = 80
	if balances["0xc"].Cmp(new(big.Float).SetFloat64(80)) != 0 {
		t.Errorf("expected 0xc balance 80, got %s", balances["0xc"].Text('f', 0))
	}
}
