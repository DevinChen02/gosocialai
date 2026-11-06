package handler

import (
	"net/http"

	"github.com/gorilla/mux"
)

func InitRouter() *mux.Router {
    router := mux.NewRouter()
	// all POST request using \posts will be sent to uploadHandler
    router.Handle("/posts", http.HandlerFunc(uploadHandler)).Methods("POST") 
    return router
}