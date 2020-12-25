package server

import (
	"chat/api/inputs"
	"chat/pkg/messaging"
	"fmt"
	"net"
)

const protocolIdBytes int = 8
const commandIdBytes int = 4
const packetIdBytes int = 2
const crcBytes int = 4

func RunUdp() {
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
		var inputHolder []byte = make([]byte, 1024)
		bytesRead, addr, _ := connection.ReadFromUDP(inputHolder)

		// buffer := &bytes.Buffer{}
		// err := binary.Write(buffer, binary.LittleEndian, inputHolder[:bytesRead])
		// if err != nil {
		// 	fmt.Printf("Err: %v", err)
		// 	return
		// }

		// payload := buffer.Bytes()
		payload := inputHolder[:bytesRead]

		var protocolId = payload[:protocolIdBytes]
		fmt.Println("===================================")
		fmt.Printf("Protocol ID: %s\n", string(protocolId))
		var commandId = payload[protocolIdBytes : protocolIdBytes+commandIdBytes]
		fmt.Printf("Command ID: %s\n", string(commandId))
		var packetId = payload[protocolIdBytes+commandIdBytes : protocolIdBytes+commandIdBytes+packetIdBytes]
		fmt.Printf("Packet ID: %s\n", string(packetId))
		body := payload[protocolIdBytes+commandIdBytes+packetIdBytes : len(payload)-crcBytes]
		fmt.Printf("Body: %s\n", string(body))
		var crc = payload[len(payload)-crcBytes:]
		fmt.Printf("CRC: %s\n", string(crc))
		fmt.Println("===================================")

		var response []byte
		copy(response, payload)

		var responseBody []byte
		switch string(body) {
		case "get":
			filter := inputs.GetMessagesFilter{
				Room: "eredar",
			}
			messages := messaging.GetMessages(filter)
			fmt.Printf("Got %+v\n", messages)
			for _, m := range messages {
				responseBody = append(responseBody, m.Room...)
				responseBody = append(responseBody, m.Text...)
				responseBody = append(responseBody, m.Time...)
			}

		case "send":
			message := inputs.SendMessageInput{
				Room: "Eredar", // TODO: Parse input to room and text
				Text: string(body),
			}
			payload := messaging.SendMessage(message)
			for _, m := range payload {
				responseBody = append(responseBody, m.Room...)
				responseBody = append(responseBody, m.Text...)
				responseBody = append(responseBody, m.Time...)
			}

		case "STOP":
			fmt.Println("Exiting UDP server!")
			return
		}

		var packet []byte
		packet = append(packet, protocolId...)
		packet = append(packet, commandId...)
		packet = append(packet, packetId...)
		packet = append(packet, responseBody...)
		packet = append(packet, crc...)

		reply := packet
		fmt.Printf("Reply will be %s\n", string(reply))
		_, err = connection.WriteToUDP(reply, addr)
		if err != nil {
			fmt.Println(err)
			return
		}
	}
}
