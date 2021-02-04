package server

import (
	"bytes"
	"chat/api/inputs"
	"chat/api/types"
	"chat/pkg/messaging"
	"encoding/binary"
	"fmt"
	"net"
	"sync"
)

const protocolIdBytes byte = 8
const commandIdBytes byte = 4
const packetIdBytes byte = 2
const bodyBytes byte = 128
const crcBytes byte = 4

func RunUdp(wg *sync.WaitGroup) {
	server, err := net.ResolveUDPAddr(network, port)
	if err != nil {
		fmt.Println(err)
		return
	}

	connection, err := net.ListenUDP(network, server)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer connection.Close()

	for {
		var input []byte = make([]byte, protocolIdBytes+commandIdBytes+packetIdBytes+bodyBytes+crcBytes)
		bytesRead, addr, err := connection.ReadFromUDP(input)
		if err != nil {
			fmt.Printf("Err: %v", err)
			return
		}

		buffer := &bytes.Buffer{}
		err = binary.Write(buffer, binary.LittleEndian, input[:bytesRead])
		if err != nil {
			fmt.Printf("Err: %v", err)
			return
		}

		payload := buffer.Bytes()

		protocolId := payload[:protocolIdBytes]
		commandId := payload[protocolIdBytes : protocolIdBytes+commandIdBytes]
		packetId := payload[protocolIdBytes+commandIdBytes : protocolIdBytes+commandIdBytes+packetIdBytes]
		body := payload[protocolIdBytes+commandIdBytes+packetIdBytes : protocolIdBytes+commandIdBytes+packetIdBytes+bodyBytes]
		crc := payload[protocolIdBytes+commandIdBytes+packetIdBytes+bodyBytes:]

		commandId = bytes.TrimRight(commandId, "\000") // Trim empty bytes from [4]byte commandId
		theCommand := string(commandId)

		body = bytes.TrimRight(body, "\000") // Trim empty bytes from [4]byte body

		switch theCommand {
		case "STOP":
			fmt.Println("Exiting UDP server!")
			wg.Done()
			return

		case "get":
			body = getChatMessages(body)

		case "send":
			body = sendChatMessage(body)
		}

		var reply []byte = make([]byte, protocolIdBytes+commandIdBytes+packetIdBytes+bodyBytes+crcBytes)
		copy(reply[:protocolIdBytes], protocolId[:])
		copy(reply[protocolIdBytes:protocolIdBytes+commandIdBytes], commandId[:])
		copy(reply[protocolIdBytes+commandIdBytes:protocolIdBytes+commandIdBytes+packetIdBytes], packetId[:])
		copy(reply[protocolIdBytes+commandIdBytes+packetIdBytes:protocolIdBytes+commandIdBytes+packetIdBytes+bodyBytes], body[:])
		copy(reply[protocolIdBytes+commandIdBytes+packetIdBytes+bodyBytes:], crc[:])

		_, err = connection.WriteToUDP(reply, addr)
		if err != nil {
			fmt.Println(err)
			return
		}
	}
}

func getChatMessages(body []byte) []byte {
	filter := inputs.GetMessagesFilter{
		Room: string(body[:]),
	}

	messages := messaging.GetMessages(filter)

	someResult := &bytes.Buffer{}

	for _, message := range messages {
		err := binary.Write(someResult, binary.LittleEndian, convertResponseToBytes(message))
		if err != nil {
			fmt.Printf("Error formatting a response: %v\n", err)
			return make([]byte, 0)
		}
	}

	return someResult.Bytes()
}

func sendChatMessage(body []byte) []byte {
	input := inputs.SendMessageInput{
		Room: string(body[:3]),
		Text: string(body[3:]),
	}

	messages := messaging.SendMessage(input)

	someResult := &bytes.Buffer{}

	for _, message := range messages {
		err := binary.Write(someResult, binary.LittleEndian, convertResponseToBytes(message))
		if err != nil {
			fmt.Printf("Error formatting a response: %v\n", err)
		}
	}

	return someResult.Bytes()
}

func convertResponseToBytes(r types.Message) []byte {
	responseBuffer := &bytes.Buffer{}
	err := binary.Write(responseBuffer, binary.LittleEndian, []byte(fmt.Sprintf("%+v", r)))

	if err != nil {
		fmt.Printf("Error occurred: %s\n", err)
	}

	return responseBuffer.Bytes()
}
