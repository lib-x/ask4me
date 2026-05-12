// Package main demonstrates SSE streaming mode (Stream: true).
// In this mode you receive events in real time including request.created
// which carries the interaction_url.
package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/lib-x/ask4me"
)

func main() {
	const (
		endpoint = "http://localhost:8080/v1/ask"
		apiKey   = "change-me"
	)

	result, err := ask4me.Ask(ask4me.AskOptions{
		Endpoint: endpoint,
		APIKey:   apiKey,
		Stream:   true, // SSE mode
		Payload: &ask4me.Payload{
			Title: "Ask4Me SSE Demo",
			Body:  "请点击按钮或输入文字。",
			MCD: ask4me.NewMCD().
				Buttons(
					ask4me.Button{Label: "Approve", Value: "approve"},
					ask4me.Button{Label: "Reject", Value: "reject"},
				).Build(),
			ExpiresInSeconds: 300,
		},
		OnEvent: func(ev *ask4me.Event) {
			fmt.Printf("[event] type=%-20s id=%s", ev.Type, ev.ID)
			if ev.InteractionURL != "" {
				fmt.Printf("  interaction_url=%s", ev.InteractionURL)
			}
			fmt.Println()
		},
	})
	if err != nil {
		log.Fatalf("ask failed: %v", err)
	}

	fmt.Printf("\nrequest_id:    %s\n", result.RequestID)
	fmt.Printf("last_event_id: %s\n", result.LastEventID)

	if result.Result != nil {
		out, _ := json.MarshalIndent(json.RawMessage(result.Result.Raw), "", "  ")
		fmt.Println("\nfinal event:")
		fmt.Println(string(out))
	}
}
