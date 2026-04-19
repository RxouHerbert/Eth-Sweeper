package service

import (
	"eth-sweeper/model"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type RiskService struct {
	etherscan *EtherscanClient
}

func NewRiskService(etherscan *EtherscanClient) *RiskService {
	return &RiskService{etherscan: etherscan}
}

func (s *RiskService) Evaluate(address string) (*model.RiskScoreResponse, error) {
	address = strings.ToLower(address)
	var factors []model.RiskFactor
	totalScore := 0

	// Factor 1: Direct label check
	if label := LookupAddress(address); label != nil {
		switch label.Tag {
		case "mixer":
			score := 80
			factors = append(factors, model.RiskFactor{
				Name:   "direct_label_mixer",
				Score:  score,
				Detail: fmt.Sprintf("Address is a known mixer: %s", label.Name),
			})
			totalScore += score
		case "scam":
			score := 90
			factors = append(factors, model.RiskFactor{
				Name:   "direct_label_scam",
				Score:  score,
				Detail: fmt.Sprintf("Address is a known scam: %s", label.Name),
			})
			totalScore += score
		}
	}

	// Fetch normal transactions for interaction analysis
	txs, err := s.etherscan.FetchNormalTxRaw(address, 1, 500)
	if err != nil {
		return nil, fmt.Errorf("fetch transactions for risk analysis: %w", err)
	}

	// Factor 2: Mixer interactions
	mixerTxCount := 0
	for _, tx := range txs {
		counterparty := strings.ToLower(tx.From)
		if counterparty == address {
			counterparty = strings.ToLower(tx.To)
		}
		if label := LookupAddress(counterparty); label != nil && label.Tag == "mixer" {
			mixerTxCount++
		}
	}
	if mixerTxCount > 0 {
		score := mixerTxCount * 10
		if score > 40 {
			score = 40
		}
		factors = append(factors, model.RiskFactor{
			Name:   "mixer_interactions",
			Score:  score,
			Detail: fmt.Sprintf("Interacted with mixer addresses %d time(s)", mixerTxCount),
		})
		totalScore += score
	}

	// Factor 3: Scam interactions
	scamTxCount := 0
	for _, tx := range txs {
		counterparty := strings.ToLower(tx.From)
		if counterparty == address {
			counterparty = strings.ToLower(tx.To)
		}
		if label := LookupAddress(counterparty); label != nil && label.Tag == "scam" {
			scamTxCount++
		}
	}
	if scamTxCount > 0 {
		score := scamTxCount * 15
		if score > 30 {
			score = 30
		}
		factors = append(factors, model.RiskFactor{
			Name:   "scam_interactions",
			Score:  score,
			Detail: fmt.Sprintf("Interacted with scam addresses %d time(s)", scamTxCount),
		})
		totalScore += score
	}

	// Factor 4: Account age
	if len(txs) > 0 {
		// txs are sorted desc, so last element is oldest
		oldestTx := txs[len(txs)-1]
		ts, err := strconv.ParseInt(oldestTx.TimeStamp, 10, 64)
		if err == nil {
			age := time.Since(time.Unix(ts, 0))
			if age < 30*24*time.Hour {
				factors = append(factors, model.RiskFactor{
					Name:   "account_age",
					Score:  15,
					Detail: "Account is less than 30 days old",
				})
				totalScore += 15
			} else if age < 90*24*time.Hour {
				factors = append(factors, model.RiskFactor{
					Name:   "account_age",
					Score:  5,
					Detail: "Account is less than 90 days old",
				})
				totalScore += 5
			}
		}
	}

	// Factor 5: High frequency transactions
	if len(txs) > 0 {
		// Calculate transactions per month based on time range
		newestTS, err1 := strconv.ParseInt(txs[0].TimeStamp, 10, 64)
		oldestTS, err2 := strconv.ParseInt(txs[len(txs)-1].TimeStamp, 10, 64)
		if err1 == nil && err2 == nil && newestTS > oldestTS {
			durationMonths := float64(newestTS-oldestTS) / (30.0 * 24.0 * 3600.0)
			if durationMonths < 1 {
				durationMonths = 1
			}
			txPerMonth := float64(len(txs)) / durationMonths
			if txPerMonth > 100 {
				factors = append(factors, model.RiskFactor{
					Name:   "high_frequency",
					Score:  10,
					Detail: fmt.Sprintf("High transaction frequency: %.0f tx/month", txPerMonth),
				})
				totalScore += 10
			}
		}
	}

	// Cap at 100
	if totalScore > 100 {
		totalScore = 100
	}

	// Determine level
	level := "low"
	switch {
	case totalScore >= 75:
		level = "critical"
	case totalScore >= 50:
		level = "high"
	case totalScore >= 25:
		level = "medium"
	}

	return &model.RiskScoreResponse{
		Address: address,
		Score:   totalScore,
		Level:   level,
		Factors: factors,
	}, nil
}
