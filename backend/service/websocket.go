package service

import (
	"encoding/json"
	"eth-sweeper/model"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type WSClient struct {
	Hub     *WSHub
	Conn    *websocket.Conn
	Address string
	ChainID string
	Send    chan []byte
}

type WSHub struct {
	clients    map[*WSClient]bool
	Register   chan *WSClient
	Unregister chan *WSClient
	mu         sync.RWMutex
	factory    *ClientFactory
}

type WSMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type WSSubscribe struct {
	Address string `json:"address"`
	Chain   string `json:"chain"`
}

type WSTxUpdate struct {
	Address      string              `json:"address"`
	Chain        string              `json:"chain"`
	Transactions []model.Transaction `json:"transactions"`
}

func NewWSHub(factory *ClientFactory) *WSHub {
	return &WSHub{
		clients:    make(map[*WSClient]bool),
		Register:   make(chan *WSClient),
		Unregister: make(chan *WSClient),
		factory:    factory,
	}
}

func (h *WSHub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("[ws] client connected: %s (chain %s)", client.Address, client.ChainID)

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
			}
			h.mu.Unlock()
			log.Printf("[ws] client disconnected: %s", client.Address)
		}
	}
}

func (h *WSHub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

func (c *WSClient) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		if c.Conn != nil {
			c.Conn.Close()
		}
	}()

	if c.Conn == nil {
		return
	}

	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		var msg WSMessage
		if json.Unmarshal(message, &msg) != nil {
			continue
		}

		if msg.Type == "subscribe" {
			var sub WSSubscribe
			if json.Unmarshal(msg.Payload, &sub) == nil {
				c.Address = sub.Address
				if sub.Chain != "" {
					chain, err := GetChainInfo(sub.Chain)
					if err == nil {
						c.ChainID = chain.ChainID
					}
				}
			}
		}
	}
}

func (c *WSClient) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		if c.Conn != nil {
			c.Conn.Close()
		}
	}()

	for {
		select {
		case message, ok := <-c.Send:
			if c.Conn == nil {
				return
			}
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			if c.Conn == nil {
				return
			}
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// StartPolling polls for new transactions for all connected clients
func (h *WSHub) StartPolling() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	lastSeen := make(map[string]string)

	for range ticker.C {
		h.mu.RLock()
		type target struct {
			address string
			chainID string
		}
		targets := make(map[string]target)
		for client := range h.clients {
			if client.Address == "" {
				continue
			}
			key := client.ChainID + ":" + client.Address
			targets[key] = target{client.Address, client.ChainID}
		}
		h.mu.RUnlock()

		for key, t := range targets {
			if h.factory == nil {
				continue
			}

			chainName := "ethereum"
			for _, ch := range GetSupportedChains() {
				if ch.ChainID == t.chainID {
					chainName = ch.Name
					break
				}
			}

			client := h.factory.GetClientOrDefault(chainName)
			txs, err := client.FetchNormalTxRaw(t.address, 1, 5)
			if err != nil || len(txs) == 0 {
				continue
			}

			latestHash := txs[0].Hash
			prevHash, exists := lastSeen[key]
			lastSeen[key] = latestHash

			if !exists || prevHash == latestHash {
				continue
			}

			var newTxs []model.Transaction
			for _, tx := range txs {
				if tx.Hash == prevHash {
					break
				}
				newTxs = append(newTxs, model.Transaction{
					Hash:        tx.Hash,
					From:        tx.From,
					To:          tx.To,
					Value:       weiToEth(tx.Value),
					Asset:       "ETH",
					Category:    "external",
					BlockNumber: tx.BlockNumber,
					Timestamp:   unixToISO(tx.TimeStamp),
				})
			}

			if len(newTxs) == 0 {
				continue
			}

			update := WSTxUpdate{
				Address:      t.address,
				Chain:        chainName,
				Transactions: newTxs,
			}
			payload, _ := json.Marshal(update)
			msg := WSMessage{Type: "tx_update", Payload: payload}
			data, _ := json.Marshal(msg)

			h.mu.RLock()
			for c := range h.clients {
				if c.Address == t.address && c.ChainID == t.chainID {
					select {
					case c.Send <- data:
					default:
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}
