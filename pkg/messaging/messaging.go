package messaging

import (
	"chat/api/inputs"
	"log"
)

func Send(message inputs.SendMessage) {
	log.Printf("Got message: %+v", message)
}
