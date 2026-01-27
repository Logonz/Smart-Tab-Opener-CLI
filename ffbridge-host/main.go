package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

type Msg map[string]any

// Native Messaging framing: 4-byte little endian length + JSON bytes
func nmRead(r io.Reader) (Msg, error) {
	lenBuf := make([]byte, 4)
	_, err := io.ReadFull(r, lenBuf)
	if err != nil {
		return nil, err
	}
	n := binary.LittleEndian.Uint32(lenBuf)
	if n == 0 || n > 10*1024*1024 {
		return nil, fmt.Errorf("invalid message length: %d", n)
	}
	data := make([]byte, n)
	_, err = io.ReadFull(r, data)
	if err != nil {
		return nil, err
	}
	var m Msg
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func nmWrite(w io.Writer, m Msg) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	lenBuf := make([]byte, 4)
	binary.LittleEndian.PutUint32(lenBuf, uint32(len(data)))
	if _, err := w.Write(lenBuf); err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func randomTokenHex(nbytes int) string {
	b := make([]byte, nbytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func main() {
	// Native hosts should not spam stdout/stderr; log to a file.
	logPath := os.Getenv("TEMP") + `\ffbridge-host.log`
	f, _ := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if f != nil {
		log.SetOutput(f)
	}
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	// Token protects localhost endpoint from random local requests.
	// Store in TEMP so the CLI can read it.
	token := randomTokenHex(16)
	tokenFile := os.Getenv("TEMP") + `\ffbridge-token.txt`
	_ = os.WriteFile(tokenFile, []byte(token), 0600)

	log.Printf("ffbridge-host starting, token file=%s", tokenFile)

	// Load config file (optional - may not exist)
	customConfigPath := os.Getenv("FFBRIDGE_CONFIG") // Allow override via env var
	if _, err := globalConfigManager.LoadConfig(customConfigPath); err != nil {
		log.Printf("Warning: failed to load config: %v", err)
	} else {
		log.Printf("Config loaded from: %s", GetDefaultConfigPath())
	}

	// Pipe to extension
	in := os.Stdin
	out := os.Stdout

	// We need to handle requests from CLI -> extension and wait for extension reply.
	var (
		mu       sync.Mutex
		pending  = map[string]chan Msg{} // id -> response channel
		writeMu  sync.Mutex
		shutdown = make(chan struct{})
	)

	// Reader goroutine: read messages FROM extension (responses)
	go func() {
		for {
			msg, err := nmRead(in)
			if err != nil {
				log.Printf("nmRead error: %v", err)
				close(shutdown)
				return
			}
			// correlate by id
			id, _ := msg["id"].(string)
			if id == "" {
				// unsolicited; ignore or log
				log.Printf("recv without id: %v", msg)
				continue
			}
			mu.Lock()
			ch := pending[id]
			mu.Unlock()
			if ch != nil {
				select {
				case ch <- msg:
				default:
				}
			}
		}
	}()

	// HTTP server (localhost only)
	mux := http.NewServeMux()
	mux.HandleFunc("/open", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Query().Get("token") != token {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		url := r.URL.Query().Get("url")
		if url == "" {
			http.Error(w, "missing url", http.StatusBadRequest)
			return
		}

		// Create correlation id and response channel
		id := randomTokenHex(12)
		respCh := make(chan Msg, 1)

		mu.Lock()
		pending[id] = respCh
		mu.Unlock()

		defer func() {
			mu.Lock()
			delete(pending, id)
			mu.Unlock()
		}()

		// Send to extension
		cmd := Msg{"cmd": "openOrFocus", "url": url, "id": id}

		var matchOptions map[string]any
		ruleName := r.URL.Query().Get("rule")
		autoDetect := r.URL.Query().Get("auto") == "true"

		// First, check if explicit match options are provided
		if matchOptionsJSON := r.URL.Query().Get("matchOptions"); matchOptionsJSON != "" {
			if err := json.Unmarshal([]byte(matchOptionsJSON), &matchOptions); err != nil {
				log.Printf("Invalid matchOptions JSON: %v", err)
			}
		}

		// Look up rule by name if specified (and no explicit matchOptions)
		if ruleName != "" && matchOptions == nil {
			if rule := globalConfigManager.GetRule(ruleName); rule != nil {
				matchOptions = RuleToMatchOptions(rule)
				cmd["rule"] = ruleName
				log.Printf("Using rule '%s' from config", ruleName)
			} else {
				log.Printf("Warning: rule '%s' not found in config", ruleName)
			}
		}

		// Auto-detect rule if requested (and no explicit rule or matchOptions)
		if autoDetect && ruleName == "" && matchOptions == nil {
			if rule := globalConfigManager.FindMatchingRule(url); rule != nil {
				matchOptions = RuleToMatchOptions(rule)
				cmd["rule"] = rule.Name
				log.Printf("Auto-detected rule '%s'", rule.Name)
			}
		}

		// Pass through rule name if provided (for response)
		if ruleName != "" && cmd["rule"] == nil {
			cmd["rule"] = ruleName
		}

		// Set match options if we have any
		if matchOptions != nil {
			cmd["matchOptions"] = matchOptions
		}

		writeMu.Lock()
		err := nmWrite(out, cmd)
		writeMu.Unlock()

		if err != nil {
			log.Printf("nmWrite error: %v", err)
			http.Error(w, "failed to send to firefox", http.StatusInternalServerError)
			return
		}

		// Wait for reply (with timeout)
		ctx, cancel := context.WithTimeout(r.Context(), 2500*time.Millisecond)
		defer cancel()

		var resp Msg
		select {
		case resp = <-respCh:
		case <-ctx.Done():
			http.Error(w, "timeout waiting for firefox", http.StatusGatewayTimeout)
			return
		case <-shutdown:
			http.Error(w, "native host disconnected", http.StatusServiceUnavailable)
			return
		}

		// Return JSON response
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	server := &http.Server{
		Handler: mux,
	}

	// Bind explicitly to localhost
	ln, err := net.Listen("tcp", "127.0.0.1:8765")
	if err != nil {
		log.Printf("listen error: %v", err)
		return
	}
	log.Printf("listening on http://127.0.0.1:8765")

	// Serve until stdin breaks / firefox exits
	go func() {
		_ = server.Serve(ln)
	}()

	// Keep process alive until native messaging disconnect
	<-shutdown

	_ = server.Shutdown(context.Background())
	log.Printf("ffbridge-host exiting")
}
