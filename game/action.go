package game

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const (
	ActionBid  = "bid"
	ActionStop = "stop"
)

// Action is a player's response: {"action":"bid","amount":15} or
// {"action":"stop"}.
type Action struct {
	Action string `json:"action"`
	Amount *int   `json:"amount,omitempty"`
}

// ParseAction decodes and checks the shape of a player's response. Errors
// say what is wrong so they can be shown to the player.
func ParseAction(data []byte) (Action, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var a Action
	if err := dec.Decode(&a); err != nil {
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.Is(err, io.EOF):
			return Action{}, errors.New("empty response, expected a JSON object")
		case errors.As(err, &typeErr):
			return Action{}, fmt.Errorf("field %q must be %s, got %s", typeErr.Field, typeName(typeErr.Type.String()), typeErr.Value)
		}
		return Action{}, fmt.Errorf("invalid JSON: %v", err)
	}
	if dec.More() {
		return Action{}, errors.New("extra data after the JSON object")
	}

	switch a.Action {
	case "":
		return Action{}, errors.New(`missing "action" field, expected "bid" or "stop"`)
	case ActionBid:
		if a.Amount == nil {
			return Action{}, errors.New(`"bid" needs an integer "amount"`)
		}
	case ActionStop:
		if a.Amount != nil {
			return Action{}, errors.New(`"stop" takes no "amount"`)
		}
	default:
		return Action{}, fmt.Errorf(`unknown action %q, expected "bid" or "stop"`, a.Action)
	}
	return a, nil
}

func typeName(goType string) string {
	switch goType {
	case "int", "*int":
		return "an integer"
	}
	return "a " + goType
}
