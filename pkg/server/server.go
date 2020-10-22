package server

import (
	"chat/pkg/messaging"
	"fmt"
	"log"
	"net/http"
)

type MessageInput struct {
	Text string `json:"Text"`
}

func Run() {
	fmt.Println("Starting server")
	http.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			log.Fatal("Wrong method\n")
			return
		}

		parseErr := r.ParseForm()
		if parseErr != nil {
			log.Fatalf("Parsing error: %v\n", parseErr)
			return
		}

		parsedBody := MessageInput{
			Text: r.PostForm.Get("Text"),
		}

		messaging.Send(parsedBody)
		fmt.Fprintf(w, "You sent: %v\n", parsedBody)
	})

	log.Fatal(http.ListenAndServe(":5000", nil))
}
