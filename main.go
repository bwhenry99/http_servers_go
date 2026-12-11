package main

import (
	"fmt"
	"net/http"
)

func readyHandler(writer http.ResponseWriter, req *http.Request) {
	writer.Header().Add("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(200)
	writer.Write([]byte("OK"))
}

func main() {
	fmt.Printf("Creating Server\n")
	servMux := http.NewServeMux()

	servMux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("."))))
	servMux.HandleFunc("/healthz", readyHandler)
	servStruct := http.Server{}

	servStruct.Handler = servMux
	servStruct.Addr = ":8080"

	err := servStruct.ListenAndServe()

	if err != nil {
		fmt.Printf(err.Error())
	}

}
