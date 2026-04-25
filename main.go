package main

import (
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"sync"
	"time"

	"auction-simulator/auction"
	"auction-simulator/bidder"
	"auction-simulator/config"
	"auction-simulator/model"
	"auction-simulator/output"
)

func main() {
	cfg := config.Parse()
	config.Apply(cfg)

	if cfg.VCPULimit == 0 {
		cfg.VCPULimit = runtime.GOMAXPROCS(0)
	}

	config.Print(cfg)

	rng := rand.New(rand.NewSource(cfg.Seed))

	bidders := make([]*bidder.Bidder, cfg.NumBidders)
	for i := 0; i < cfg.NumBidders; i++ {
		bidders[i] = bidder.New(i+1, cfg.NumAttributes, rng)
	}

	auctions := make([]*auction.Auction, cfg.NumAuctions)
	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	for i := 0; i < cfg.NumAuctions; i++ {
		attrs := make([]float64, cfg.NumAttributes)
		for j := range attrs {
			attrs[j] = math.Round(rng.Float64()*10000) / 100 // 0.00 to 100.00
		}
		auctions[i] = auction.New(i+1, attrs, timeout, bidders)
	}

	results := make([]model.AuctionResult, cfg.NumAuctions)
	var wg sync.WaitGroup

	fmt.Printf("Running %d concurrent auctions...\n\n", cfg.NumAuctions)
	overallStart := time.Now()

	for i, a := range auctions {
		wg.Add(1)
		go func(idx int, auc *auction.Auction) {
			defer wg.Done()
			results[idx] = auc.Run()
		}(i, a)
	}

	wg.Wait()
	overallEnd := time.Now()
	totalDuration := overallEnd.Sub(overallStart)

	fmt.Println("Results:")
	for _, r := range results {
		if r.Winner != nil {
			fmt.Printf("  Auction %2d: Winner=Bidder#%-3d  Bid=%-10.2f  Bids=%d/%d\n",
				r.AuctionID, r.Winner.BidderID, r.Winner.Amount, r.BidsRcvd, r.TotalBidder)
		} else {
			fmt.Printf("  Auction %2d: No bids received\n", r.AuctionID)
		}
	}

	fmt.Println()
	fmt.Println("Timing:")
	fmt.Printf("  First auction started: %s\n", overallStart.Format(time.RFC3339Nano))
	fmt.Printf("  Last auction ended:    %s\n", overallEnd.Format(time.RFC3339Nano))
	fmt.Printf("  Total wall-clock time: %.3fs\n", totalDuration.Seconds())

	outputDir := "output"
	for _, r := range results {
		if err := output.WriteAuctionResult(outputDir, r); err != nil {
			fmt.Printf("Error writing auction %d: %v\n", r.AuctionID, err)
		}
	}
	if err := output.WriteSummary(outputDir, results, totalDuration, cfg); err != nil {
		fmt.Printf("Error writing summary: %v\n", err)
	}

	fmt.Printf("\nOutput written to: %s/\n", outputDir)
}
