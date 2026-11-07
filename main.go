package main

import (
	"fmt"
	"log"
	"net/http"

	"gosocialai/backend"
	"gosocialai/handler"
)

func main() {
    fmt.Println("started-service")

    backend.InitElasticsearchBackend()

    log.Fatal(http.ListenAndServe(":8080", handler.InitRouter()))
}