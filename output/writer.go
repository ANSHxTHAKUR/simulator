package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"auction-simulator/model"
)

func WriteAuctionResult(dir string, result model.AuctionResult) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	filename := filepath.Join(dir, fmt.Sprintf("auction_%02d.json", result.AuctionID))
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func WriteSummary(dir string, results []model.AuctionResult, totalDuration time.Duration, cfg model.Config) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	auctions := make([]model.SummaryAuction, len(results))
	for i, r := range results {
		winnerID := -1
		winningBid := 0.0
		if r.Winner != nil {
			winnerID = r.Winner.BidderID
			winningBid = r.Winner.Amount
		}
		auctions[i] = model.SummaryAuction{
			AuctionID:    r.AuctionID,
			WinnerBidder: winnerID,
			WinningBid:   winningBid,
			BidsReceived: r.BidsRcvd,
		}
	}

	var firstStart, lastEnd time.Time
	for i, r := range results {
		if i == 0 || r.StartedAt.Before(firstStart) {
			firstStart = r.StartedAt
		}
		if i == 0 || r.EndedAt.After(lastEnd) {
			lastEnd = r.EndedAt
		}
	}

	summary := model.Summary{
		Config: model.SummaryConfig{
			NumAuctions:   cfg.NumAuctions,
			NumBidders:    cfg.NumBidders,
			NumAttributes: cfg.NumAttributes,
			TimeoutMs:     cfg.TimeoutMs,
			VCPULimit:     cfg.VCPULimit,
			MemoryLimitMB: cfg.MemoryLimitMB,
			Seed:          cfg.Seed,
		},
		TotalDurationMs: totalDuration.Milliseconds(),
		FirstStart:      firstStart,
		LastEnd:         lastEnd,
		Auctions:        auctions,
	}

	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return err
	}

	filename := filepath.Join(dir, "summary.json")
	return os.WriteFile(filename, data, 0644)
}
