package cmd

import (
	"chat/examples"
	"chat/pkg/server"
)

func Bootstrap() {
	go server.RunUdp()
	examples.RunUdpClient()
}
