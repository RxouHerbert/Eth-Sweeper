package service

import (
	"bytes"
	"encoding/csv"
	"eth-sweeper/model"
	"fmt"
)

type CSVService struct {
	etherscan *EtherscanClient
}

func NewCSVService(etherscan *EtherscanClient) *CSVService {
	return &CSVService{etherscan: etherscan}
}

func (s *CSVService) Export(address string, category string) ([]byte, error) {
	resp, err := s.etherscan.GetTransactions(address, "", 10000)
	if err != nil {
		return nil, fmt.Errorf("fetch transactions: %w", err)
	}

	txs := resp.Transactions
	if category != "" {
		filtered := make([]model.Transaction, 0)
		for _, tx := range txs {
			if tx.Category == category {
				filtered = append(filtered, tx)
			}
		}
		txs = filtered
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	if err := w.Write([]string{
		"Hash", "From", "To", "Value", "Asset", "Category", "Block", "Timestamp",
	}); err != nil {
		return nil, fmt.Errorf("write csv header: %w", err)
	}

	for _, tx := range txs {
		if err := w.Write([]string{
			tx.Hash, tx.From, tx.To, tx.Value, tx.Asset, tx.Category, tx.BlockNumber, tx.Timestamp,
		}); err != nil {
			return nil, fmt.Errorf("write csv row: %w", err)
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("flush csv: %w", err)
	}

	return buf.Bytes(), nil
}
