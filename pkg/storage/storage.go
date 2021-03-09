package storage

import (
	"chat/api/inputs"
	"chat/api/types"
	"fmt"
	"log"
	"os"
	"time"
)

var messages []types.Message = []types.Message{{Room: "eredar", Time: time.Now().UTC().Format(time.RFC3339), Text: "asd"}}

func GetMessages(filter inputs.GetMessagesFilter) []types.Message {
	fmt.Printf("Filter: %+v\n", filter)
	room := filter.Room

	if room == "" {
		return []types.Message{}
	}

	var filteredMessages []types.Message

	for _, message := range messages {
		if message.Room == room {
			filteredMessages = append(filteredMessages, message)
		}
	}

	return filteredMessages
}

func SaveMessage(message types.Message) []types.Message {
	messages = append(messages, message)

	fmt.Printf("In memory: %+v\n", messages)

	logMessageToFile(message)

	return messages
}

func logMessageToFile(message types.Message) {
	file, err := os.OpenFile("msg.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println(err)
	}
	defer file.Close()

	logger := log.New(file, "", 0)
	logger.Printf("%+v", message)
}
