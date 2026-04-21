package service

import "testing"

func TestNewWSHub(t *testing.T) {
	hub := NewWSHub(nil)
	if hub == nil {
		t.Fatal("expected non-nil hub")
	}
	if hub.ClientCount() != 0 {
		t.Errorf("expected 0 clients, got %d", hub.ClientCount())
	}
}

func TestWSHub_RegisterUnregister(t *testing.T) {
	hub := NewWSHub(nil)
	go hub.Run()

	client := &WSClient{
		Hub:     hub,
		Address: "0xabc",
		ChainID: "1",
		Send:    make(chan []byte, 256),
	}

	hub.Register <- client

	client2 := &WSClient{
		Hub:     hub,
		Address: "0xdef",
		ChainID: "1",
		Send:    make(chan []byte, 256),
	}
	hub.Register <- client2

	hub.Unregister <- client
}
