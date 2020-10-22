package messaging

import (
	"chat/api/inputs"
	"chat/api/types"
	"chat/pkg/storage"
	"log"
)

func SendMessage(input inputs.SendMessage) []types.Message {
	log.Printf("Got message: %+v", input)
	var message types.Message = types.Message{
		Text: input.Text,
	}
	return storage.SaveMessage(message)
}
