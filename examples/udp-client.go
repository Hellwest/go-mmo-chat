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
		body, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println(err)
			return
		}

		bodyBytesWithNewLine := []byte(body)
		bodyBytes := bodyBytesWithNewLine[:len(bodyBytesWithNewLine)-1]

		packet := types.UDPPacket{
			ProtocolId: [8]byte{1, 1, 1, 1},
			CommandId:  [4]byte{1, 1},
			PacketId:   [2]byte{1},
			Body:       bodyBytes,
			Crc:        [4]byte{1, 1},
		}

		byteObject := []byte(fmt.Sprintf("%v", packet)) // Object with '{}'
		bytePacket := byteObject[1 : len(byteObject)-1] // Object without '{}' (pure payload) - May be omitted because server also strips the brackets

		buffer := &bytes.Buffer{}
		err = binary.Write(buffer, binary.LittleEndian, bytePacket)
		if err != nil {
			fmt.Printf("%v", err)
			return
		}

		fmt.Printf("Client entered: %b\n", buffer.Bytes())

		_, err = client.Write(buffer.Bytes()) // FIXME: Extract body from payload
		if body == "STOP" {
			fmt.Println("Exiting UDP client!")
			return
		}

		if err != nil {
			fmt.Println(err)
			return
		}

		// TODO: Test if buffer is being overwritten after reading from UDP
		bytesNumber, _, err := client.ReadFromUDP(buffer.Bytes())
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("Received reply: %b\n", buffer.Bytes()[:bytesNumber])
	}
}
