package conf

// Bootstrap is the root config structure
type Bootstrap struct {
	App    *App    `json:"app"`
	Server *Server `json:"server"`
	Orionx *Orionx `json:"orionx"`
	Log    *Log    `json:"log"`
	Data   *Data   `json:"data"`
}

type Data struct {
	Database *struct {
		Driver string `json:"driver"`
		Source string `json:"source"`
	} `json:"database"`
}

type App struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type Server struct {
	Http *HTTP `json:"http"`
}

type HTTP struct {
	Addr    string `json:"addr"`
	Timeout string `json:"timeout"`
}

type Orionx struct {
	PusherKey string   `json:"pusher_key"`
	Cluster   string   `json:"cluster"`
	Markets   []string `json:"markets"`
	Orderbook *struct {
		DepthDefault int `json:"depth_default"`
	} `json:"orderbook"`
	Trades *struct {
		BufferSize int `json:"buffer_size"`
	} `json:"trades"`
	ApiKey    string `json:"api_key"`
	SecretKey string `json:"secret_key"`
}

type Log struct {
	Level string `json:"level"`
}
