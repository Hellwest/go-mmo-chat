package messaging

import (
	"chat/api/types"
	"log"
)

func Send(message types.MessageInput) {
	log.Printf("Got message: %+v", message)
}
