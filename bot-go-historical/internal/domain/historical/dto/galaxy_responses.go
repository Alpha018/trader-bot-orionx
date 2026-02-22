package dto

type GalaxyCandle struct {
	ID     string `json:"_id"`
	Open   string `json:"open"`
	High   string `json:"high"`
	Low    string `json:"low"`
	Close  string `json:"close"`
	Volume string `json:"volume"`
	Time   int64  `json:"time"`
}

type GalaxyTrade struct {
	ID     string  `json:"_id"`
	Price  float64 `json:"price"`
	Amount float64 `json:"amount"`
	Time   int64   `json:"date"`
	Sell   bool    `json:"sell"`
}

type MarketTradeHistoryResponse struct {
	Data struct {
		MarketTradeHistory []struct {
			ID     string  `json:"_id"`
			Date   int64   `json:"date"`
			Price  float64 `json:"price"`
			Amount float64 `json:"amount"`
		} `json:"marketTradeHistory"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}
