package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Printf("Creating Server\n")
	servMux := http.NewServeMux()

	servStruct := http.Server{}

	servStruct.Handler = servMux
	servStruct.Addr = ":8080"

	err := servStruct.ListenAndServe()

	if err != nil {
		fmt.Printf(err.Error())
	}

}
