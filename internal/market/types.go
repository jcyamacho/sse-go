package market

type Symbol string

const (
	SymbolAAPL  Symbol = "AAPL"
	SymbolGOOGL Symbol = "GOOGL"
	SymbolMSFT  Symbol = "MSFT"
)

var DefaultSymbols = []Symbol{SymbolAAPL, SymbolGOOGL, SymbolMSFT}

var defaultPrices = map[Symbol]float64{
	SymbolAAPL:  150.0,
	SymbolGOOGL: 2800.0,
	SymbolMSFT:  300.0,
}

type Quote struct {
	Symbol Symbol  `json:"symbol"`
	Price  float64 `json:"price"`
}
