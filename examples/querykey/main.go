// Package main demonstrates AuthQueryKey mode: the API key is sent as a
// ?key= query parameter instead of an Authorization header.
// Use this only when you cannot set request headers.
// Warning: query params may appear in server/proxy logs.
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
		AuthMode: ask4me.AuthQueryKey, // key sent as ?key=change-me
		Payload: &ask4me.Payload{
			Title:            "Ask4Me Query-Key Demo",
			Body:             "Click a button to respond.",
			MCD:              ask4me.NewMCD().Buttons(ask4me.Button{Label: "OK", Value: "ok"}).Build(),
			ExpiresInSeconds: 300,
		},
	})
	if err != nil {
		log.Fatalf("ask failed: %v", err)
	}

	out, _ := json.MarshalIndent(json.RawMessage(result.Result.Raw), "", "  ")
	fmt.Println(string(out))
}
