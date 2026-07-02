package handlers

import (
	"encoding/json"
	"net/http"

	"example.com/go-worker/lib/queue"
)

func EnqueueHandler(w http.ResponseWriter, r *http.Request) {
	var body queue.JobRequest
	_ = json.NewDecoder(r.Body).Decode(&body)

	result, err := queue.Enqueue(body)
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": result})
}
