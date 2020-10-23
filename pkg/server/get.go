package server

import (
	"chat/api/inputs"
	"chat/pkg/messaging"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

func getHandler(fn func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		fn(w, r)
	}
}

func getMessages(w http.ResponseWriter, r *http.Request) {
	url, err := url.Parse(r.URL.String())
	if err != nil {
		log.Fatal(err)
	}

	params := url.Query()

	filter := inputs.GetMessagesFilter{
		Room: params.Get("room"),
	}

	fmt.Fprintf(w, "%+v", messaging.GetMessages(filter))
}
