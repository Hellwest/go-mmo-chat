package storage

import (
	"chat/api/types"
	"fmt"
)

var messages []types.Message

func SaveMessage(message types.Message) []types.Message {
	messages = append(messages, message)

	fmt.Printf("In memory: %+v\n", messages)

	return messages
}
