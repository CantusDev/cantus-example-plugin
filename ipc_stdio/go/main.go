package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type rpcRequest struct {
	Method string         `json:"method"`
	Params map[string]any `json:"params"`
}

type rpcResponse struct {
	Result any     `json:"result"`
	Error  *string `json:"error"`
}

func reply(result any, errMsg *string) {
	b, _ := json.Marshal(rpcResponse{Result: result, Error: errMsg})
	fmt.Println(string(b))
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			msg := err.Error()
			reply(nil, &msg)
			continue
		}

		switch req.Method {
		case "handshake":
			reply(map[string]any{
				"name":         "example-go",
				"version":      "0.1.0",
				"source_names": []string{},
			}, nil)
		case "load_item":
			reply(nil, nil)
		case "open_stream":
			msg := "not implemented"
			reply(nil, &msg)
		case "on_event":
			reply(nil, nil)
		case "handle_http":
			reply(map[string]any{"status": 404, "headers": map[string]string{}, "body": []int{}}, nil)
		default:
			msg := fmt.Sprintf("unknown method: %s", req.Method)
			reply(nil, &msg)
		}
	}
}
