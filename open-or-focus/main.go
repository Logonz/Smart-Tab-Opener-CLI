package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func main() {
	target := flag.String("url", "", "URL to open or focus in Firefox")
	flag.Parse()

	if *target == "" {
		fmt.Fprintln(os.Stderr, "Usage: ff-open-or-focus -url https://example.com")
		os.Exit(2)
	}

	tokenFile := os.Getenv("TEMP") + `\ffbridge-token.txt`
	tokenBytes, err := os.ReadFile(tokenFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Bridge token not found. Is Firefox running with the extension loaded?")
		os.Exit(1)
	}
	token := strings.TrimSpace(string(tokenBytes))

	u := "http://127.0.0.1:8765/open?token=" + url.QueryEscape(token) + "&url=" + url.QueryEscape(*target)

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to reach bridge. Is Firefox running with the extension loaded?")
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		fmt.Fprintf(os.Stderr, "Error: %s\n%s\n", resp.Status, string(body))
		os.Exit(1)
	}

	// Pretty print JSON reply
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		fmt.Println(string(body))
		return
	}
	pretty, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(pretty))
}
