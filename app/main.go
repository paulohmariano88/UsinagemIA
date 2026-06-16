package main

import (
	"fmt"
	"log"
	"net/http"
	"usinagemia/handle"
)

func main() {
	routes()
	host := "0.0.0.0"
	port := ":8181"
	fmt.Printf("Servidor rodando em http://localhost%s\n", port)
	if err := http.ListenAndServe(host+port, nil);
		err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
}

func routes() {
	handle.IndexPage()
	http.HandleFunc("/analyze", handle.AnalisysHandle)
}

