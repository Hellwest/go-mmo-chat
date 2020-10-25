package server

import (
	"bytes"
	"encoding/binary"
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

		buffer := &bytes.Buffer{}
		err := binary.Write(buffer, binary.LittleEndian, inputHolder[:bytesRead])
		if err != nil {
			fmt.Printf("Err: %v", err)
			return
		}

		payload := buffer.Bytes()

		// TODO: Extract message fields
		body := payload[protocolIdBytes+commandIdBytes+packetIdBytes : len(payload)-crcBytes]
		fmt.Printf("Body: %s\n", string(body))
		// var protocolId = payload[:protocolIdBytes]
		// var commandId = payload[protocolIdBytes : protocolIdBytes+commandIdBytes]
		// var packetId = payload[protocolIdBytes+commandIdBytes : protocolIdBytes+commandIdBytes+packetIdBytes]
		// var crc = payload[len(payload)-crcBytes:]

		if string(body) == "STOP" {
			fmt.Println("Exiting UDP server!")
			return
		}

		reply := payload
		_, err = connection.WriteToUDP(reply, addr)
		if err != nil {
			fmt.Println(err)
			return
		}
	}
}
