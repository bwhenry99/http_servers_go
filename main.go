package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (config *apiConfig) middilewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		config.fileserverHits.Add(1)
		next.ServeHTTP(writer, req)
	})
}

func (config *apiConfig) reqCountHandler(writer http.ResponseWriter, req *http.Request) {
	writer.Header().Add("Content-Type", "text/html; charset=utf-8")
	writer.WriteHeader(200)
	text := fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, config.fileserverHits.Load())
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

func validateChirpHandler(writer http.ResponseWriter, req *http.Request) {
	type params struct {
		Body string `json:"body"`
	}

	type cleaned struct {
		Body string `json:"cleaned_body"`
	}

	type jsonErr struct {
		Error string `json:"error"`
	}

	decoder := json.NewDecoder(req.Body)
	par := params{}
	err := decoder.Decode(&par)

	if err != nil {
		respBody := jsonErr{"Bad Chirp"}
		dat, err2 := json.Marshal(respBody)
		if err2 != nil {
			fmt.Printf("Error marshalling JSON: %s", err)
			writer.WriteHeader(500)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(400)
		writer.Write(dat)
		return
	}

	if len(par.Body) > 140 {
		respBody := jsonErr{"Chirp is too long"}
		dat, err2 := json.Marshal(respBody)
		if err2 != nil {
			fmt.Printf("Error marshalling JSON: %s", err)
			writer.WriteHeader(500)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(400)
		writer.Write(dat)
		return
	}

	words := strings.Split(par.Body, " ")
	for i, word := range words {
		lword := strings.ToLower(word)
		if lword == "kerfuffle" || lword == "sharbert" || lword == "fornax" {
			words[i] = "****"
		}
	}
	par.Body = strings.Join(words, " ")

	respBody := cleaned{par.Body}
	dat, err2 := json.Marshal(respBody)
	if err2 != nil {
		fmt.Printf("Error marshalling JSON: %s", err)
		writer.WriteHeader(500)
		return
	}
	writer.Header().Add("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(200)
	writer.Write(dat)
}

func main() {
	fmt.Printf("Creating Server\n")
	config := apiConfig{}
	servMux := http.NewServeMux()
	fsHandle := http.StripPrefix("/app", http.FileServer(http.Dir(".")))

	//servMux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("."))))
	servMux.Handle("/app/", config.middilewareMetricsInc(fsHandle))
	servMux.HandleFunc("GET /admin/metrics", config.reqCountHandler)
	servMux.HandleFunc("POST /admin/reset", config.resetCountHandler)
	servMux.HandleFunc("GET /api/healthz", readyHandler)
	servMux.HandleFunc("POST /api/validate_chirp", validateChirpHandler)
	servStruct := http.Server{}

	servStruct.Handler = servMux
	servStruct.Addr = ":8080"

	err := servStruct.ListenAndServe()

	if err != nil {
		fmt.Printf(err.Error())
	}

}
