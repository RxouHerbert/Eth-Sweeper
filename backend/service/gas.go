package service

import (
	"eth-sweeper/model"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"
)

type GasService struct {
	etherscan *EtherscanClient
}

func NewGasService(etherscan *EtherscanClient) *GasService {
	return &GasService{etherscan: etherscan}
}

func (s *GasService) Analyze(address string) (*model.GasAnalyticsResponse, error) {
	txs, err := s.etherscan.FetchNormalTxRaw(address, 1, 10000)
	if err != nil {
		return nil, fmt.Errorf("fetch transactions: %w", err)
	}

	address = strings.ToLower(address)
	var outgoing []model.EtherscanNormalTx
	for _, tx := range txs {
		if strings.ToLower(tx.From) == address {
			outgoing = append(outgoing, tx)
		}
	}

	if len(outgoing) == 0 {
		return &model.GasAnalyticsResponse{
			TotalTxCount:  0,
			TotalGasUsed:  "0",
			TotalGasSpent: "0",
			AvgGasPerTx:   "0",
			MaxGasTx:      "",
			MaxGasSpent:   "0",
			Monthly:       []model.GasMonthly{},
		}, nil
	}

	totalGasUsed := new(big.Int)
	totalGasSpentWei := new(big.Int)
	maxGasSpentWei := new(big.Int)
	maxGasTxHash := ""
	monthlyMap := make(map[string]*monthlyAccum)

	for _, tx := range outgoing {
		gasUsed := new(big.Int)
		gasUsed.SetString(tx.GasUsed, 10)

		gasPrice := new(big.Int)
		gasPrice.SetString(tx.GasPrice, 10)

		gasSpent := new(big.Int).Mul(gasUsed, gasPrice)

		totalGasUsed.Add(totalGasUsed, gasUsed)
		totalGasSpentWei.Add(totalGasSpentWei, gasSpent)

		if gasSpent.Cmp(maxGasSpentWei) > 0 {
			maxGasSpentWei.Set(gasSpent)
			maxGasTxHash = tx.Hash
		}

		month := timestampToMonth(tx.TimeStamp)
		if month != "" {
			acc, ok := monthlyMap[month]
			if !ok {
				acc = &monthlyAccum{
					gasUsed:  new(big.Int),
					gasSpent: new(big.Int),
				}
				monthlyMap[month] = acc
			}
			acc.txCount++
			acc.gasUsed.Add(acc.gasUsed, gasUsed)
			acc.gasSpent.Add(acc.gasSpent, gasSpent)
		}
	}

	monthly := make([]model.GasMonthly, 0, len(monthlyMap))
	for month, acc := range monthlyMap {
		monthly = append(monthly, model.GasMonthly{
			Month:    month,
			TxCount:  acc.txCount,
			GasUsed:  acc.gasUsed.String(),
			GasSpent: weiToEth(acc.gasSpent.String()),
		})
	}
	sort.Slice(monthly, func(i, j int) bool {
		return monthly[i].Month < monthly[j].Month
	})

	avgGas := new(big.Int).Div(totalGasUsed, big.NewInt(int64(len(outgoing))))

	return &model.GasAnalyticsResponse{
		TotalTxCount:  len(outgoing),
		TotalGasUsed:  totalGasUsed.String(),
		TotalGasSpent: weiToEth(totalGasSpentWei.String()),
		AvgGasPerTx:   avgGas.String(),
		MaxGasTx:      maxGasTxHash,
		MaxGasSpent:   weiToEth(maxGasSpentWei.String()),
		Monthly:       monthly,
	}, nil
}

type monthlyAccum struct {
	txCount  int
	gasUsed  *big.Int
	gasSpent *big.Int
}

func timestampToMonth(ts string) string {
	unix := new(big.Int)
	if _, ok := unix.SetString(ts, 10); !ok {
		return ""
	}
	t := time.Unix(unix.Int64(), 0).UTC()
	return t.Format("2006-01")
}
