package server

import (
	"chat/api/inputs"
	"chat/pkg/messaging"
	"fmt"
	"log"
	"net/http"
)

func postHandler(fn func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		fn(w, r)
	}
}

func sendMessage(w http.ResponseWriter, r *http.Request) {
	parseErr := r.ParseForm()
	if parseErr != nil {
		log.Fatalf("Parsing error: %v", parseErr)
		return
	}

	input := inputs.SendMessage{
		Room: r.PostForm.Get("Room"),
		Text: r.PostForm.Get("Text"),
	}

	fmt.Fprintf(w, "%+v", messaging.SendMessage(input))
}
