package bidder

import (
	"math"
	"math/rand"
	"time"

	"auction-simulator/model"
)

type Bidder struct {
	ID      int
	Weights []float64
	rng     *rand.Rand
}

func New(id int, numAttributes int, rng *rand.Rand) *Bidder {
	weights := make([]float64, numAttributes)
	for i := range weights {
		weights[i] = rng.Float64()
	}
	return &Bidder{
		ID:      id,
		Weights: weights,
		rng:     rand.New(rand.NewSource(rng.Int63())),
	}
}

func (b *Bidder) Bid(attributes []float64) (model.Bid, bool) {
	// 5% chance the bidder drops out
	if b.rng.Float64() < 0.05 {
		return model.Bid{}, false
	}

	// Simulate network/compute latency: 10ms to 3000ms
	latency := time.Duration(10+b.rng.Intn(2990)) * time.Millisecond
	time.Sleep(latency)

	// Compute bid as dot product of weights and attributes
	var amount float64
	for i := range b.Weights {
		amount += b.Weights[i] * attributes[i]
	}

	// Add Gaussian noise (stddev = 5% of base bid)
	noise := b.rng.NormFloat64() * (amount * 0.05)
	amount = math.Max(0, amount+noise)

	return model.Bid{
		BidderID:  b.ID,
		Amount:    math.Round(amount*100) / 100,
		LatencyMs: latency.Milliseconds(),
		Latency:   latency,
	}, true
}
