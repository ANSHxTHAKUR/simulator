# Auction Simulator

A concurrent auction simulator written in Go. Runs 40 auctions simultaneously with 100 bidders each, collecting bids based on weighted attribute evaluation with configurable timeouts and resource constraints.

## How It Works

1. **100 bidders** are created, each with a unique weight vector for evaluating auction attributes
2. **40 auctions** are generated, each with 20 random attributes (values 0-100)
3. All 40 auctions run **concurrently** using goroutines
4. Each bidder computes a bid as `dot(weights, attributes) + noise` with random latency (10ms-3s)
5. Auctions close after a **2-second timeout** — only bids received before the deadline count
6. The **highest bid** wins each auction
7. ~5% of bidders randomly "drop out" and don't submit a bid

## Build & Run

```bash
go build -o auction-simulator .
./auction-simulator
```

### With Custom Parameters

```bash
./auction-simulator \
  --auctions 40 \
  --bidders 100 \
  --attributes 20 \
  --timeout 2000 \
  --seed 42 \
  --vcpu 2 \
  --memory 512
```

### CLI Flags

| Flag           | Default | Description                              |
|----------------|---------|------------------------------------------|
| `--auctions`   | 40      | Number of concurrent auctions            |
| `--bidders`    | 100     | Number of bidders per auction            |
| `--attributes` | 20      | Number of attributes per auction object  |
| `--timeout`    | 2000    | Auction timeout in milliseconds          |
| `--seed`       | 42      | Random seed for reproducibility          |
| `--vcpu`       | 0       | Max vCPUs (GOMAXPROCS); 0 = all available|
| `--memory`     | 0       | Memory limit in MB; 0 = no limit         |

## Reproducibility and Re-runs

Output files in `output/` are **overwritten** every time you run the program.

- **Same seed = same results.** The `--seed` flag (default: 42) controls all randomness — bidder weights, attribute values, latencies, dropouts. Running twice with the same seed produces identical output.
- **Different seed = different results.** Change the seed to get fresh results:

```bash
./auction-simulator --seed 99
```

If you want to preserve a previous run's output, copy the `output/` folder before re-running:

```bash
cp -r output/ output_run1/
./auction-simulator --seed 99
```

## Resource Standardization

```bash
# Limit to 2 CPU cores and 512MB RAM
./auction-simulator --vcpu 2 --memory 512
```

- `--vcpu` sets `runtime.GOMAXPROCS()` to limit goroutine scheduling to N OS threads. This controls how many CPU cores Go uses.
- `--memory` sets `debug.SetMemoryLimit()` (Go 1.19+) to cap heap memory usage. The garbage collector works harder to stay under this limit.

Both values are logged at startup and recorded in `output/summary.json` so results are reproducible across different machines.

## Output

### Per-Auction Files

Each auction writes a JSON file to `output/auction_XX.json`:

```json
{
  "auction_id": 1,
  "attributes": [72.14, 31.88, ...],
  "timeout_ms": 2000,
  "total_bidders": 100,
  "bids_received": 87,
  "bids_timed_out": 8,
  "bids_dropped": 5,
  "bids": [
    {"bidder_id": 42, "amount": 145.67, "latency_ms": 312},
    ...
  ],
  "winner": {"bidder_id": 42, "amount": 145.67, "latency_ms": 187},
  "started_at": "2026-04-24T10:30:00.000Z",
  "ended_at": "2026-04-24T10:30:02.001Z",
  "duration_ms": 2001
}
```

### Summary File

A `output/summary.json` captures the overall run:

```json
{
  "config": { "num_auctions": 40, "num_bidders": 100, ... },
  "total_duration_ms": 2150,
  "first_auction_start": "...",
  "last_auction_end": "...",
  "auctions": [
    {"auction_id": 1, "winner_bidder_id": 42, "winning_bid": 203.15, "bids_received": 87},
    ...
  ]
}
```

## How to Verify Correctness

After running the simulator, check these things:

| What to check | How | Expected |
|---|---|---|
| All 40 auction files + summary exist | `ls output/*.json \| wc -l` | 41 |
| Wall-clock time is ~2 seconds | Look at "Total wall-clock time" in console output | ~2.0s (not 80s) |
| Every auction has a winner | Every line in results shows `Winner=Bidder#XX` | No "No bids received" |
| Not all bidders responded | Right side of results shows `Bids=XX/100` | 55-75, never 100/100 |
| Bids + timed out + dropped = 100 | Open any `output/auction_XX.json` | `bids_received + bids_timed_out + bids_dropped = 100` |
| Resource config applied | Open `output/summary.json`, check `config` block | Matches CLI flags |

**Key proof of concurrency:** If 40 auctions each with a 2s timeout complete in ~2s total, they ran in parallel. Sequential execution would take ~80s.

## Architecture

```
main.go                  Orchestrates auctions, measures wall-clock time
├── config/config.go     CLI flags, GOMAXPROCS, GOMEMLIMIT
├── model/types.go       Shared types (Bid, AuctionResult, Config)
├── bidder/bidder.go     Weighted random bid computation with latency
├── auction/auction.go   Goroutine-per-bidder, channel collection, timeout
└── output/writer.go     JSON file writer for results and summary
```

**Concurrency model:** Each auction is a goroutine. Each bidder within an auction is a sub-goroutine that sends bids through a buffered channel. A `select` with `time.After` handles the timeout.
