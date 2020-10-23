package messaging

import (
	"chat/api/inputs"
	"chat/api/types"
	"chat/pkg/storage"
	"log"
	"time"
)

func SendMessage(input inputs.SendMessage) []types.Message {
	log.Printf("Got message: %+v", input)
	var message types.Message = types.Message{
		Room: input.Room,
		Time: time.Now().UTC().Format(time.RFC3339),
		Text: input.Text,
	}
	return storage.SaveMessage(message)
}
