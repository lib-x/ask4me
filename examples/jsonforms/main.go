// Package main demonstrates using JSON Forms for a schema-driven form.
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

	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"name": { "type": "string", "minLength": 1 },
			"age":  { "type": "integer", "minimum": 0 }
		},
		"required": ["name"]
	}`)

	uischema := json.RawMessage(`{
		"type": "VerticalLayout",
		"elements": [
			{ "type": "Control", "scope": "#/properties/name" },
			{ "type": "Control", "scope": "#/properties/age" }
		]
	}`)

	initialData := json.RawMessage(`{ "age": 18 }`)

	result, err := ask4me.Ask(ask4me.AskOptions{
		Endpoint: endpoint,
		APIKey:   apiKey,
		Payload: &ask4me.Payload{
			Title: "JSON Forms Demo",
			Body:  "Please fill in the form.",
			JSONForms: &ask4me.JSONFormsConfig{
				Schema:      schema,
				UISchema:    uischema,
				Data:        initialData,
				SubmitLabel: "Submit",
			},
			ExpiresInSeconds: 600,
		},
	})
	if err != nil {
		log.Fatalf("ask failed: %v", err)
	}

	// result.Result.Data.Payload contains the form values submitted by the user.
	if result.Result != nil && result.Result.Data != nil {
		fmt.Printf("event type: %s\n", result.Result.Type)
		if len(result.Result.Data.Payload) > 0 {
			out, _ := json.MarshalIndent(result.Result.Data.Payload, "", "  ")
			fmt.Printf("form data:\n%s\n", string(out))
		}
	}
}
