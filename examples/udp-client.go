package examples

import (
	"bufio"
	"bytes"
	"chat/api/types"
	"encoding/binary"
	"fmt"
	"net"
	"os"
)

const network string = "udp4" // UDP IPv4-only
const host string = "localhost"
const port string = ":3940"
const address string = host + port

func RunUdpClient() {
	server, _ := net.ResolveUDPAddr(network, address)
	client, err := net.DialUDP(network, nil, server)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer client.Close()

	for {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print(">> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println(err)
			return
		}

		input = input[:len(input)-1] // trim newline

		p := types.NewUDPPacket(
			[8]byte{'c', 'h', 'a', 't'},
			[4]byte{'s', 'e', 'n', 'd'},
			[2]byte{'1'},
			[]byte(input),
			[4]byte{'o', 'n', 'e'},
		)

		var packet []byte
		packet = append(packet, p.ProtocolId[:]...)
		packet = append(packet, p.CommandId[:]...)
		packet = append(packet, p.PacketId[:]...)
		packet = append(packet, p.Body[:]...)
		packet = append(packet, p.Crc[:]...)

		fmt.Printf("Packet in binary view: %b\n", packet[:])
		fmt.Printf("Packet in string view: %s\n", string(packet[:]))

		buffer := &bytes.Buffer{}
		err = binary.Write(buffer, binary.LittleEndian, packet)
		if err != nil {
			fmt.Printf("%v", err)
			return
		}

		_, err = client.Write(buffer.Bytes())
		if input == "STOP" {
			fmt.Println("Exiting UDP client!")
			return
		}

		if err != nil {
			fmt.Println(err)
			return
		}

		// responseBuffer := &bytes.Buffer{}
		var respHolder []byte = make([]byte, 8192)
		// fmt.Printf("Type (%T): %v\n", buffer, buffer)
		bytesRead, _, err := client.ReadFromUDP(respHolder)
		if err != nil {
			fmt.Println(err)
			return
		}
		responseBuffer := &bytes.Buffer{}
		var response []byte = respHolder[:bytesRead]
		err = binary.Write(responseBuffer, binary.LittleEndian, response)
		if err != nil {
			return
		}
		fmt.Printf("Client received packet: %s\n", string(responseBuffer.Bytes()))
	}
}
