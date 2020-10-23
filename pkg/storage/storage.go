package storage

import (
	"chat/api/types"
	"fmt"
	"log"
	"os"
)

var messages []types.Message

func SaveMessage(message types.Message) []types.Message {
	messages = append(messages, message)

	fmt.Printf("In memory: %+v\n", messages)

	logMessageToFile(message)

	return messages
}

func logMessageToFile(message types.Message) {
	f, err := os.OpenFile("msg.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println(err)
	}
	defer f.Close()

	logger := log.New(f, "", log.LstdFlags)
	logger.Println(message.Text)
}
