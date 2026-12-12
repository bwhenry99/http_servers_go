package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (config *apiConfig) middilewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		config.fileserverHits.Add(1)
		fmt.Print("Incrementing req count")
		next.ServeHTTP(writer, req)
	})
}

func (config *apiConfig) reqCountHandler(writer http.ResponseWriter, req *http.Request) {
	writer.Header().Add("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(200)
	text := fmt.Sprintf("Hits: %d\n", config.fileserverHits.Load())
	writer.Write([]byte(text))
}

func (config *apiConfig) resetCountHandler(writer http.ResponseWriter, req *http.Request) {
	config.fileserverHits.Store(0)
	writer.WriteHeader(200)
}

func readyHandler(writer http.ResponseWriter, req *http.Request) {
	writer.Header().Add("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(200)
	writer.Write([]byte("OK"))
}

func main() {
	fmt.Printf("Creating Server\n")
	config := apiConfig{}
	servMux := http.NewServeMux()
	fsHandle := http.StripPrefix("/app", http.FileServer(http.Dir(".")))

	//servMux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("."))))
	servMux.Handle("/app", config.middilewareMetricsInc(fsHandle))
	servMux.HandleFunc("/metrics", config.reqCountHandler)
	servMux.HandleFunc("/reset", config.resetCountHandler)
	servMux.HandleFunc("/healthz", readyHandler)
	servStruct := http.Server{}

	servStruct.Handler = servMux
	servStruct.Addr = ":8080"

	err := servStruct.ListenAndServe()

	if err != nil {
		fmt.Printf(err.Error())
	}

}
