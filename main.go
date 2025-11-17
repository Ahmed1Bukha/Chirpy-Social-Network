package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}


func main(){
	cfg:= apiConfig{
		fileserverHits: atomic.Int32{
			
		},
	}
	mux := http.NewServeMux()
	mux.Handle("/app/",cfg.middlewareMetricsInc(http.StripPrefix("/app/",http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz",func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type","text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})
	mux.HandleFunc("GET /api/metrics",func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		hits:= fmt.Sprintf("Hits: %v",cfg.fileserverHits.Load())
		w.Write([]byte(hits))
	})
	mux.HandleFunc("POST /api/reset",func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		cfg.fileserverHits.Store(0)
	})
	serStuct:= http.Server{
		Handler: mux,
		Addr: ":8080",
	}
	err:= serStuct.ListenAndServe()
	if err !=nil{
		 log.Fatal(err)
	}
}


func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        cfg.fileserverHits.Add(1)
        next.ServeHTTP(w, r)
    })
}