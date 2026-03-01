package sse

import (
	"log"
	"net/http"
)

func EventsHandler(subscriber Subscriber) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		events := subscriber.Subscribe()
		defer subscriber.Unsubscribe(events)

		for {
			select {
			case <-r.Context().Done():
				return
			case event, ok := <-events:
				if !ok {
					return
				}
				if _, err := w.Write(event.Bytes()); err != nil {
					log.Printf("failed to write event: %v", err)
					return
				}
				flusher.Flush()
			}
		}
	})
}

func RegisterRoutes(mux *http.ServeMux, subscriber Subscriber) {
	mux.Handle("/events", EventsHandler(subscriber))
}
