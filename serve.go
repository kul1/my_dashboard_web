// serve.go previews the my_dashboard website on this Mac before you push it.
//
//	go run serve.go        then open http://localhost:8000
package main

import (
	"log"
	"net/http"
)

func main() {
	addr := "localhost:8000"
	log.Printf("my_dashboard site at http://%s  (Ctrl-C to stop)", addr)
	log.Fatal(http.ListenAndServe(addr, http.FileServer(http.Dir("."))))
}
