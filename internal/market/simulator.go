package market

import (
	"context"
	"maps"
	"math/rand"
	"time"
)

type RandomSource interface {
	Intn(int) int
	Float64() float64
}

type Simulator struct {
	symbols  []Symbol
	prices   map[Symbol]float64
	interval time.Duration
	rand     RandomSource
}

func NewDefaultSimulator() *Simulator {
	return NewSimulator(DefaultSymbols, defaultPrices, 300*time.Millisecond, rand.New(rand.NewSource(time.Now().UnixNano())))
}

func NewSimulator(symbols []Symbol, prices map[Symbol]float64, interval time.Duration, rnd RandomSource) *Simulator {
	if len(symbols) == 0 {
		symbols = DefaultSymbols
	}

	if interval <= 0 {
		interval = 300 * time.Millisecond
	}

	if rnd == nil {
		rnd = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	copiedSymbols := append([]Symbol(nil), symbols...)
	copiedPrices := make(map[Symbol]float64, len(prices))
	maps.Copy(copiedPrices, prices)

	for _, symbol := range copiedSymbols {
		if _, ok := copiedPrices[symbol]; !ok {
			copiedPrices[symbol] = 0
		}
	}

	return &Simulator{
		symbols:  copiedSymbols,
		prices:   copiedPrices,
		interval: interval,
		rand:     rnd,
	}
}

func (s *Simulator) Run(ctx context.Context, emit func(Quote)) {
	if emit == nil {
		return
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.runWithTicks(ctx, ticker.C, emit)
}

func (s *Simulator) runWithTicks(ctx context.Context, ticks <-chan time.Time, emit func(Quote)) {
	if emit == nil || len(s.symbols) == 0 {
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			symbol := s.symbols[s.rand.Intn(len(s.symbols))]
			change := (s.rand.Float64() - 0.5) * 10
			s.prices[symbol] += change

			emit(Quote{Symbol: symbol, Price: s.prices[symbol]})
		}
	}
}
