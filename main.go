package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

var logFilePath = time.Now().Format("2006-01-02") + ".log"

var accessLog *log.Logger

func init() {
	f, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatalf("open log file: %v", err)
	}
	accessLog = log.New(io.MultiWriter(os.Stdout, f), "", log.LstdFlags)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func withAccessLog(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next(rec, r)
		accessLog.Printf("%s %s %s %d", r.Method, r.URL.Path, r.RemoteAddr, rec.status)
	}
}

func main() {
	http.HandleFunc("/", withAccessLog(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello from Docker!")
	}))

	http.HandleFunc("/health", withAccessLog(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK")
	}))

	log.Printf("Server running on port 8090, logging to %s", logFilePath)
	log.Fatal(http.ListenAndServe(":8090", nil))
}
