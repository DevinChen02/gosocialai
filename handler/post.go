package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"gosocialai/model"
)

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	// 1. process request: json string -> Post object
    // Parse from body of request to get a json object.
    fmt.Println("Received one upload request")
    decoder := json.NewDecoder(r.Body)
    var p model.Post
    if err := decoder.Decode(&p); err != nil {
        panic(err)
    }

	// 2. call service
	// TODO

	// 3. construct response
    fmt.Fprintf(w, "Post received: %s\n", p.Message)
}