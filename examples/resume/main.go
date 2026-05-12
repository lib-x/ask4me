// Package main demonstrates pre-generating a request_id for idempotency
// and resuming a dropped connection.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/lib-x/ask4me"
)

func main() {
	const (
		endpoint  = "http://localhost:8080/v1/ask"
		apiKey    = "change-me"
		requestID = "req_myjob_20260512_0001" // pre-allocated, idempotent
	)

	// First attempt: short timeout to simulate a dropped connection.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := ask4me.Ask(ask4me.AskOptions{
		Endpoint:  endpoint,
		APIKey:    apiKey,
		Context:   ctx,
		RequestID: requestID,
		Payload: &ask4me.Payload{
			RequestID: requestID,
			Title:     "Approve deployment?",
			Body:      "请确认是否继续部署到生产环境。",
			MCD: ask4me.NewMCD().
				Buttons(
					ask4me.Button{Label: "Deploy", Value: "deploy"},
					ask4me.Button{Label: "Abort", Value: "abort"},
				).Build(),
			ExpiresInSeconds: 600,
		},
	})
	if err != nil {
		fmt.Printf("first attempt ended (expected timeout): %v\n", err)
	}

	// Resume: reuse the same request_id without re-sending the payload.
	fmt.Println("resuming…")
	result, err := ask4me.Ask(ask4me.AskOptions{
		Endpoint:  endpoint,
		APIKey:    apiKey,
		RequestID: requestID, // body is not resent when RequestID is non-empty
	})
	if err != nil {
		log.Fatalf("resume failed: %v", err)
	}

	out, _ := json.MarshalIndent(json.RawMessage(result.Result.Raw), "", "  ")
	fmt.Println(string(out))
}
