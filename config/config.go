package config

import (
	"flag"
	"fmt"
	"runtime"
	"runtime/debug"

	"auction-simulator/model"
)

func Parse() model.Config {
	numAuctions := flag.Int("auctions", 40, "number of concurrent auctions")
	numBidders := flag.Int("bidders", 100, "number of bidders per auction")
	numAttributes := flag.Int("attributes", 20, "number of attributes per auction object")
	timeoutMs := flag.Int("timeout", 2000, "auction timeout in milliseconds")
	vcpu := flag.Int("vcpu", 0, "max vCPUs (GOMAXPROCS); 0 = use all available")
	memoryMB := flag.Int("memory", 0, "memory limit in MB (GOMEMLIMIT); 0 = no limit")
	seed := flag.Int64("seed", 42, "random seed for reproducibility")
	flag.Parse()

	return model.Config{
		NumAuctions:   *numAuctions,
		NumBidders:    *numBidders,
		NumAttributes: *numAttributes,
		TimeoutMs:     *timeoutMs,
		VCPULimit:     *vcpu,
		MemoryLimitMB: *memoryMB,
		Seed:          *seed,
	}
}

func Apply(cfg model.Config) {
	if cfg.VCPULimit > 0 {
		runtime.GOMAXPROCS(cfg.VCPULimit)
	} else {
		cfg.VCPULimit = runtime.GOMAXPROCS(0)
	}

	if cfg.MemoryLimitMB > 0 {
		limit := int64(cfg.MemoryLimitMB) * 1024 * 1024
		debug.SetMemoryLimit(limit)
	}
}

func Print(cfg model.Config) {
	effectiveProcs := runtime.GOMAXPROCS(0)
	fmt.Println("Auction Simulator")
	fmt.Println("=================")
	fmt.Printf("Config: %d auctions, %d bidders, %dms timeout, %d attributes\n",
		cfg.NumAuctions, cfg.NumBidders, cfg.TimeoutMs, cfg.NumAttributes)
	fmt.Printf("Resources: GOMAXPROCS=%d, MemoryLimit=%dMB\n", effectiveProcs, cfg.MemoryLimitMB)
	fmt.Printf("Seed: %d\n\n", cfg.Seed)
}
