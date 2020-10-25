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

		p := types.UDPPacket{
			ProtocolId: [8]byte{'t', 'e', 's', 't'},
			CommandId:  [4]byte{'i', 'd'},
			PacketId:   [2]byte{'1'},
			Body:       []byte(input),
			Crc:        [4]byte{'o', 'n', 'e'},
		}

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

		_, _, err = client.ReadFromUDP(buffer.Bytes())
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("Client received packet: %s\n", buffer.String())
	}
}
