// Command go-example sends a chat completion and a streaming request through
// Baton using only the Go standard library.
//
//	BATON_URL=http://127.0.0.1:8080/v1 BATON_TOKEN=dev-token go run ./examples/go
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func main() {
	base := envOr("BATON_URL", "http://127.0.0.1:8080/v1")
	model := envOr("BATON_MODEL", "qwen2.5-0.5b-instruct")
	body := func(stream bool) []byte {
		b, _ := json.Marshal(map[string]any{
			"model":    model,
			"stream":   stream,
			"messages": []map[string]string{{"role": "user", "content": "Say hello in five words."}},
		})
		return b
	}
	post := func(stream bool) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, base+"/chat/completions", bytes.NewReader(body(stream)))
		req.Header.Set("Authorization", "Bearer "+os.Getenv("BATON_TOKEN"))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "HTTP", resp.Status)
			os.Exit(1)
		}
		return resp
	}

	resp := post(false)
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || len(out.Choices) == 0 {
		fmt.Fprintln(os.Stderr, "bad response:", err)
		os.Exit(1)
	}
	resp.Body.Close()
	fmt.Println("non-streaming:", out.Choices[0].Message.Content)

	resp = post(true)
	defer resp.Body.Close()
	fmt.Print("streaming:     ")
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := strings.TrimPrefix(sc.Text(), "data: ")
		if line == "" || line == sc.Text() || line == "[DONE]" {
			continue
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(line), &chunk) == nil && len(chunk.Choices) > 0 {
			fmt.Print(chunk.Choices[0].Delta.Content)
		}
	}
	fmt.Println()
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
