package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type message struct {
	Type string `json:"type"`
	CommandID string `json:"command_id,omitempty"`
	Command string `json:"command,omitempty"`
	Status string `json:"status,omitempty"`
	SessionID string `json:"session_id,omitempty"`
	Approved bool `json:"approved,omitempty"`
	At time.Time `json:"at,omitempty"`
}

func main() {
	endpoint := flag.String("url", "ws://127.0.0.1:8080/api/v1/ws", "WebSocket endpoint")
	token := flag.String("token", "", "device token")
	name := flag.String("name", "Windows TV Simulator", "simulator display name")
	autoApprove := flag.Bool("auto-approve-sessions", false, "automatically approve remote control sessions (simulator only)")
	flag.Parse()
	if *token == "" { log.Fatal("missing -token; register a development device first") }
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+*token)
	conn, response, err := websocket.DefaultDialer.Dial(*endpoint, headers)
	if err != nil {
		if response != nil { log.Fatalf("connect failed: %v (HTTP %s)", err, response.Status) }
		log.Fatalf("connect failed: %v", err)
	}
	defer conn.Close()
	log.Printf("%s connected to %s", *name, *endpoint)
	done := make(chan struct{})
	var writeMu sync.Mutex
	go func() {
		defer close(done)
		for {
			_, payload, err := conn.ReadMessage()
			if err != nil { log.Printf("connection closed: %v", err); return }
			var incoming message
			if json.Unmarshal(payload, &incoming) != nil { log.Printf("received frame: %s", payload); continue }
			if incoming.Type == "session.requested" {
				approved := *autoApprove
				log.Printf("CONTROL SESSION REQUEST: %s (auto-approved=%t)", incoming.SessionID, approved)
				writeMu.Lock()
				err := conn.WriteJSON(message{Type: "session.response", SessionID: incoming.SessionID, Approved: approved})
				writeMu.Unlock()
				if err != nil { log.Printf("session response failed: %v", err); return }
			} else if incoming.Type == "session.ended" {
				log.Printf("CONTROL SESSION ENDED: %s", incoming.SessionID)
			} else if incoming.Type == "remote.command" {
				log.Printf("REMOTE KEY: %s (%s)", incoming.Command, incoming.CommandID)
				ack := message{Type: "command.ack", CommandID: incoming.CommandID, Status: "simulated", At: time.Now().UTC()}
				writeMu.Lock()
				if err := conn.WriteJSON(ack); err != nil { writeMu.Unlock(); log.Printf("ack failed: %v", err); return }
				writeMu.Unlock()
			} else { log.Printf("received server message: %+v", incoming) }
		}
	}()
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	writeMu.Lock()
	_ = conn.WriteJSON(message{Type: "simulator.ready", At: time.Now().UTC()})
	writeMu.Unlock()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	for {
		select {
		case <-signals:
			_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "simulator stopped"))
			return
		case <-done: return
		case <-ticker.C:
			writeMu.Lock()
			err := conn.WriteJSON(message{Type: "simulator.heartbeat", At: time.Now().UTC()})
			writeMu.Unlock()
			if err != nil { log.Printf("heartbeat failed: %v", err); return }
		}
	}
}
