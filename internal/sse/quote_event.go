package sse

import (
	"encoding/json"

	"github.com/jcyamacho/sse-go/internal/market"
)

const StockUpdateEventName = "stock-update"

func QuoteToEvent(quote market.Quote) (Event, error) {
	data, err := json.Marshal(quote)
	if err != nil {
		return Event{}, err
	}

	return Event{Event: StockUpdateEventName, Data: data}, nil
}
