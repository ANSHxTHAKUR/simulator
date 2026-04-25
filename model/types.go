package model

import "time"

type Config struct {
	NumAuctions   int
	NumBidders    int
	NumAttributes int
	TimeoutMs     int
	VCPULimit     int
	MemoryLimitMB int
	Seed          int64
}

type Bid struct {
	BidderID  int           `json:"bidder_id"`
	Amount    float64       `json:"amount"`
	LatencyMs int64         `json:"latency_ms"`
	Latency   time.Duration `json:"-"`
}

type AuctionResult struct {
	AuctionID   int       `json:"auction_id"`
	Attributes  []float64 `json:"attributes"`
	TimeoutMs   int       `json:"timeout_ms"`
	TotalBidder int       `json:"total_bidders"`
	BidsRcvd    int       `json:"bids_received"`
	BidsTimedOut int      `json:"bids_timed_out"`
	BidsDropped int       `json:"bids_dropped"`
	Bids        []Bid     `json:"bids"`
	Winner      *Bid      `json:"winner"`
	StartedAt   time.Time `json:"started_at"`
	EndedAt     time.Time `json:"ended_at"`
	DurationMs  int64     `json:"duration_ms"`
}

type SummaryAuction struct {
	AuctionID     int     `json:"auction_id"`
	WinnerBidder  int     `json:"winner_bidder_id"`
	WinningBid    float64 `json:"winning_bid"`
	BidsReceived  int     `json:"bids_received"`
}

type Summary struct {
	Config          SummaryConfig    `json:"config"`
	TotalDurationMs int64            `json:"total_duration_ms"`
	FirstStart      time.Time        `json:"first_auction_start"`
	LastEnd         time.Time        `json:"last_auction_end"`
	Auctions        []SummaryAuction `json:"auctions"`
}

type SummaryConfig struct {
	NumAuctions   int   `json:"num_auctions"`
	NumBidders    int   `json:"num_bidders"`
	NumAttributes int   `json:"num_attributes"`
	TimeoutMs     int   `json:"timeout_ms"`
	VCPULimit     int   `json:"vcpu_limit"`
	MemoryLimitMB int   `json:"memory_limit_mb"`
	Seed          int64 `json:"seed"`
}
