package server

import (
	"log"
	"net/http"
)

func Run() {
	log.Println("Starting server")

	http.HandleFunc("/messages", getHandler(getMessages))
	http.HandleFunc("/send", postHandler(sendMessage))

	log.Fatal(http.ListenAndServe(":5000", nil))
}
