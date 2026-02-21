package public

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/gorilla/websocket"

	"orionx-marketdata/internal/application/marketdata/usecases"
)

// PusherEvent representa la estructura base de un mensaje de Pusher
type PusherEvent struct {
	Event   string          `json:"event"`
	Data    json.RawMessage `json:"data"`
	Channel string          `json:"channel,omitempty"`
}

type Client struct {
	uc      *usecases.MarketDataUseCase
	markets []string
	log     *log.Helper

	appKey  string
	cluster string
	conn    *websocket.Conn
	mu      sync.Mutex

	ctx    context.Context
	cancel context.CancelFunc
}

func NewClient(key, cluster string, markets []string, uc *usecases.MarketDataUseCase, logger log.Logger) (*Client, error) {
	return &Client{
		uc:      uc,
		markets: markets,
		log:     log.NewHelper(log.With(logger, "module", "infrastructure/orionx/ws")),
		appKey:  key,
		cluster: cluster,
	}, nil
}

func (c *Client) Start(ctx context.Context) error {
	c.log.Infof("Starting Orionx WebSocket client (Native Gorilla). Cluster: %s", c.cluster)
	c.ctx, c.cancel = context.WithCancel(ctx)

	go c.connectionLoop()

	return nil
}

func (c *Client) Stop(ctx context.Context) error {
	c.log.Info("Stopping Orionx WebSocket client")
	if c.cancel != nil {
		c.cancel()
	}
	c.mu.Lock()
	if c.conn != nil {
		_ = c.conn.Close()
	}
	c.mu.Unlock()
	return nil
}

func (c *Client) connectionLoop() {
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			err := c.connectAndListen()
			if err != nil {
				c.log.Errorf("WebSocket connection error: %v. Reconnecting in 5s...", err)
				time.Sleep(5 * time.Second)
			}
		}
	}
}

func (c *Client) connectAndListen() error {
	u := url.URL{
		Scheme: "wss",
		Host:   fmt.Sprintf("ws-%s.pusher.com", c.cluster),
		Path:   fmt.Sprintf("/app/%s", c.appKey),
	}
	q := u.Query()
	q.Set("protocol", "7")
	q.Set("client", "js")
	q.Set("version", "4.4.0")
	q.Set("flash", "false")
	u.RawQuery = q.Encode()

	maskedKey := ""
	if len(c.appKey) > 4 {
		maskedKey = c.appKey[:4] + "****"
	} else {
		maskedKey = "****"
	}
	c.log.Infof("Connecting to %s (appKey: %s)", u.String(), maskedKey)

	header := make(http.Header)
	header.Add("Origin", "https://app.orionx.com")

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), header)
	if err != nil {
		return err
	}

	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()
	defer conn.Close()

	// Handler para PING/PONG interno de Websocket (opcional, Pusher usa eventos JSON)
	// Pusher usa mensajes JSON para latidos: {"event":"pusher:ping","data":{}}

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return err
		}

		var event PusherEvent
		if err := json.Unmarshal(message, &event); err != nil {
			c.log.Errorf("failed to unmarshal pusher event: %v", err)
			continue
		}

		switch event.Event {
		case "pusher:connection_established":
			c.log.Info("Connection established. Subscribing to channels...")
			c.subscribeToChannels()
		case "pusher:ping":
			c.sendEvent("pusher:pong", map[string]string{})
		case "pusher:error":
			c.log.Errorf("Pusher server error: %s", string(event.Data))
		default:
			if event.Channel != "" {
				c.handleChannelEvent(event)
			}
		}
	}
}

func (c *Client) subscribeToChannels() {
	for _, market := range c.markets {
		// OrderBook
		obChan := fmt.Sprintf("prod-%s-orderBook", market)
		c.log.Infof("Subscribing to %s", obChan)
		c.sendEvent("pusher:subscribe", map[string]string{
			"channel": obChan,
		})

		// Trades
		trChan := fmt.Sprintf("prod-%s-trades", market)
		c.log.Infof("Subscribing to %s", trChan)
		c.sendEvent("pusher:subscribe", map[string]string{
			"channel": trChan,
		})
	}
}

func (c *Client) sendEvent(event string, data interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return
	}

	payload := map[string]interface{}{
		"event": event,
		"data":  data,
	}

	if err := c.conn.WriteJSON(payload); err != nil {
		c.log.Errorf("failed to send event %s: %v", event, err)
	}
}

func (c *Client) handleChannelEvent(e PusherEvent) {
	// Orionx envía la data como un string JSON (doble-encapsulado)
	var dStr string
	if err := json.Unmarshal(e.Data, &dStr); err != nil {
		// Si no es un string con escape, usamos el raw
		dStr = string(e.Data)
	}

	if e.Event == "new-trade" {
		c.handleTradeEvent(e.Channel, dStr)
	} else if e.Event == "new" || e.Event == "updated" || e.Event == "deleted" {
		c.handleOrderBookEvent(e.Channel, dStr, e.Event)
	}
}

func (c *Client) handleOrderBookEvent(channelName string, data string, action string) {
	market := ExtractMarketFromChannel(channelName, "prod-", "-orderBook")

	event, err := ParseOrderBookMessage(market, action, data)
	if err != nil {
		c.log.Errorf("failed to parse orderbook data for %s: %v", channelName, err)
		return
	}

	err = c.uc.HandleOrderBookEvent(event.Market, event.Action, event.Side, event.Price, event.Amount)
	if err != nil {
		c.log.Errorf("failed to handle orderbook event: %v", err)
	} else {
		c.log.Infof("OrderBook event: m=%s a=%s s=%s p=%s q=%s", event.Market, event.Action, event.Side, event.Price, event.Amount)
	}
}

func (c *Client) handleTradeEvent(channelName string, data string) {
	market := ExtractMarketFromChannel(channelName, "prod-", "-trades")
	event, err := ParseTradeMessage(market, data)
	if err != nil {
		c.log.Errorf("failed to parse trade data for %s: %v", channelName, err)
		return
	}

	err = c.uc.HandleNewTrade(event.Market, event.TradeID, event.Side, event.Price, event.Amount, event.Timestamp)
	if err != nil {
		c.log.Errorf("failed to handle new trade: %v", err)
	} else {
		c.log.Infof("Trade event: m=%s p=%s q=%s", event.Market, event.Price, event.Amount)
	}
}
