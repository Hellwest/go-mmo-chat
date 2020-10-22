package server

import (
	"fmt"
	"log"
	"net/http"
)

func Run() {
	fmt.Println("Starting server")

	http.HandleFunc("/send", postHandler(sendMessage))

	log.Fatal(http.ListenAndServe(":5000", nil))
}
