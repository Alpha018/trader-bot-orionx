package entities

type Candle struct {
	ID        string  `json:"_id"` // Orionx generated ID or composite
	Market    string  `json:"market"`
	Timestamp int64   `json:"timestamp"` // represented in ms, usually the start of the m1 period
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
}
