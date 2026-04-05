package cmd

import (
	"log"
	"net/http"
)

// Define it as a variable of type http.HandlerFunc
var healthHandler http.HandlerFunc = func(w http.ResponseWriter, req *http.Request) {
    log.Println(req.Method, req.URL.Path)
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("Server is up and running"))
}