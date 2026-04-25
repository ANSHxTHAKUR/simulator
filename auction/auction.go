package auction

import (
	"sort"
	"time"

	"auction-simulator/bidder"
	"auction-simulator/model"
)

type Auction struct {
	ID         int
	Attributes []float64
	Timeout    time.Duration
	Bidders    []*bidder.Bidder
}

func New(id int, attributes []float64, timeout time.Duration, bidders []*bidder.Bidder) *Auction {
	return &Auction{
		ID:         id,
		Attributes: attributes,
		Timeout:    timeout,
		Bidders:    bidders,
	}
}

func (a *Auction) Run() model.AuctionResult {
	startedAt := time.Now()
	bidCh := make(chan model.Bid, len(a.Bidders))
	dropCh := make(chan struct{}, len(a.Bidders))

	for _, b := range a.Bidders {
		go func(b *bidder.Bidder) {
			bid, ok := b.Bid(a.Attributes)
			if ok {
				bidCh <- bid
			} else {
				dropCh <- struct{}{}
			}
		}(b)
	}

	timer := time.After(a.Timeout)
	var bids []model.Bid
	dropped := 0
	done := 0

collecting:
	for done < len(a.Bidders) {
		select {
		case bid := <-bidCh:
			bids = append(bids, bid)
			done++
		case <-dropCh:
			dropped++
			done++
		case <-timer:
			break collecting
		}
	}

	endedAt := time.Now()

	sort.Slice(bids, func(i, j int) bool {
		return bids[i].Amount > bids[j].Amount
	})

	var winner *model.Bid
	if len(bids) > 0 {
		w := bids[0]
		winner = &w
	}

	timedOut := len(a.Bidders) - done

	return model.AuctionResult{
		AuctionID:    a.ID,
		Attributes:   a.Attributes,
		TimeoutMs:    int(a.Timeout.Milliseconds()),
		TotalBidder:  len(a.Bidders),
		BidsRcvd:     len(bids),
		BidsTimedOut: timedOut,
		BidsDropped:  dropped,
		Bids:         bids,
		Winner:       winner,
		StartedAt:    startedAt,
		EndedAt:      endedAt,
		DurationMs:   endedAt.Sub(startedAt).Milliseconds(),
	}
}
