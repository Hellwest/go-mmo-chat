package server

import (
	"chat/api/types"
	"chat/pkg/messaging"
	"fmt"
	"log"
	"net/http"
)

func Run() {
	fmt.Println("Starting server")
	http.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			log.Fatal("Wrong method")
			return
		}

		parseErr := r.ParseForm()
		if parseErr != nil {
			log.Fatalf("Parsing error: %v", parseErr)
			return
		}

		parsedBody := types.MessageInput{
			Text: r.PostForm.Get("Text"),
		}

		messaging.Send(parsedBody)
		fmt.Fprintf(w, "You sent: %+v", parsedBody)
	})

	log.Fatal(http.ListenAndServe(":5000", nil))
}
