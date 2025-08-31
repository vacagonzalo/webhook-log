package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func logRequest(r *http.Request) {
	f, err := os.OpenFile("requests.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Error abriendo archivo de log: %v", err)
		return
	}
	defer f.Close()

	logLine := fmt.Sprintf("%s %s %s %s\n", time.Now().Format(time.RFC3339), r.Method, r.URL.Path, r.RemoteAddr)
	f.WriteString(logLine)
}

func handler(w http.ResponseWriter, r *http.Request) {
	logRequest(r)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func main() {
	puerto := flag.String("puerto", "8080", "Puerto en el que escuchar")
	flag.Parse()

	http.HandleFunc("/", handler)
	addr := ":" + *puerto
	log.Printf("Servidor escuchando en %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Error iniciando servidor: %v", err)
	}
}
