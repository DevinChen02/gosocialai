package main

import (
    "fmt"
    "log"
    "net/http" 

    "gosocialai/handler"   
)
func main() {
    fmt.Println("started-service")
    log.Fatal(http.ListenAndServe(":8080", handler.InitRouter()))
}