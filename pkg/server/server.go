package server

import (
	"log"
	"net/http"
)

const network string = "udp4" // UDP IPv4-only
const port string = ":3940"

func Run() {
	log.Println("Starting server")

	http.HandleFunc("/messages", getHandler(getMessages))
	http.HandleFunc("/send", postHandler(sendMessage))

	log.Fatal(http.ListenAndServe(":5000", nil))
}
