package server

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
)

const protocolIdBytes = 8
const commandIdBytes = 4
const packetIdBytes = 2
const crcBytes = 4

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

		var payload []byte = purifyPayload(buffer.Bytes())

		if strings.TrimSpace(buffer.String()) == "STOP" { // FIXME: Extract body from payload
			fmt.Println("Exiting UDP server!")
			return
		}

		reply := make([]byte, len(payload))
		copy(reply, payload)
		_, err = connection.WriteToUDP(reply, addr)
		if err != nil {
			fmt.Println(err)
			return
		}
	}
}

func purifyPayload(bytes []byte) []byte {
	if string(bytes[:1]) == "{" {
		bytes = bytes[1:]
	}
	if string(bytes[len(bytes)-1:]) == "}" {
		bytes = bytes[:len(bytes)-1]
	}

	return bytes
}
