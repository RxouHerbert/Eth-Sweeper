package service

import (
	"encoding/json"
	"eth-sweeper/model"
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

type HoldersService struct {
	etherscan *EtherscanClient
}

func NewHoldersService(etherscan *EtherscanClient) *HoldersService {
	return &HoldersService{etherscan: etherscan}
}

func (s *HoldersService) GetTopHolders(tokenAddress string) (*model.TopHoldersResponse, error) {
	balances := make(map[string]*big.Float)
	var tokenName, tokenSymbol, tokenDecimal string
	totalTransfers := 0

	// Fetch up to 5 pages of token transfers
	for page := 1; page <= 5; page++ {
		resp, err := s.etherscan.callAPI(map[string]string{
			"module":          "account",
			"action":          "tokentx",
			"contractaddress": tokenAddress,
			"page":            strconv.Itoa(page),
			"offset":          "1000",
			"sort":            "desc",
		})
		if err != nil {
			if page == 1 {
				return nil, fmt.Errorf("failed to fetch token transfers: %w", err)
			}
			break
		}

		var txs []model.EtherscanTokenTx
		if err := json.Unmarshal(resp.Result, &txs); err != nil || len(txs) == 0 {
			break
		}

		if tokenName == "" && len(txs) > 0 {
			tokenName = txs[0].TokenName
			tokenSymbol = txs[0].TokenSymbol
			tokenDecimal = txs[0].TokenDecimal
		}

		for _, tx := range txs {
			from := strings.ToLower(tx.From)
			to := strings.ToLower(tx.To)
			value := parseTokenValue(tx.Value, tokenDecimal)

			if _, ok := balances[from]; !ok {
				balances[from] = new(big.Float)
			}
			if _, ok := balances[to]; !ok {
				balances[to] = new(big.Float)
			}
			balances[from].Sub(balances[from], value)
			balances[to].Add(balances[to], value)
		}

		totalTransfers += len(txs)

		if len(txs) < 1000 {
			break
		}
	}

	// Filter positive balances and sort
	type holder struct {
		address string
		balance *big.Float
	}
	var holders []holder
	for addr, bal := range balances {
		if bal.Cmp(new(big.Float).SetFloat64(0)) > 0 && addr != "0x0000000000000000000000000000000000000000" {
			holders = append(holders, holder{addr, bal})
		}
	}

	sort.Slice(holders, func(i, j int) bool {
		return holders[i].balance.Cmp(holders[j].balance) > 0
	})

	// Take top 50
	if len(holders) > 50 {
		holders = holders[:50]
	}

	entries := make([]model.HolderEntry, len(holders))
	for i, h := range holders {
		entries[i] = model.HolderEntry{
			Address: h.address,
			Balance: strings.TrimRight(strings.TrimRight(h.balance.Text('f', 18), "0"), "."),
			Rank:    i + 1,
		}
	}

	return &model.TopHoldersResponse{
		TokenAddress:           tokenAddress,
		TokenName:              tokenName,
		TokenSymbol:            tokenSymbol,
		Holders:                entries,
		TotalTransfersAnalyzed: totalTransfers,
	}, nil
}

func parseTokenValue(valueStr, decimalStr string) *big.Float {
	if valueStr == "" || valueStr == "0" {
		return new(big.Float)
	}
	decimals, err := strconv.Atoi(decimalStr)
	if err != nil || decimals == 0 {
		val := new(big.Float)
		val.SetString(valueStr)
		return val
	}
	val := new(big.Float)
	val.SetString(valueStr)
	divisor := new(big.Float).SetFloat64(1)
	for i := 0; i < decimals; i++ {
		divisor.Mul(divisor, new(big.Float).SetFloat64(10))
	}
	return new(big.Float).Quo(val, divisor)
}
