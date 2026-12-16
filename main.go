package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var logFilePath = time.Now().Format("2006-01-02") + ".log"

var (
	accessLog *log.Logger
	rdb       *redis.Client
)

func init() {
	f, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatalf("open log file: %v", err)
	}
	accessLog = log.New(io.MultiWriter(os.Stdout, f), "", log.LstdFlags)

	rdb = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("connect to redis: %v", err)
	}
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

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := rdb.Incr(ctx, "hits:"+r.URL.Path).Err(); err != nil {
			accessLog.Printf("redis incr failed for %s: %v", r.URL.Path, err)
		}
	}
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	var cursor uint64
	w.Header().Set("Content-Type", "text/plain")
	for {
		keys, next, err := rdb.Scan(ctx, cursor, "hits:*", 100).Result()
		if err != nil {
			http.Error(w, "redis scan failed", http.StatusInternalServerError)
			return
		}
		for _, key := range keys {
			count, err := rdb.Get(ctx, key).Int64()
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "%s %d\n", strings.TrimPrefix(key, "hits:"), count)
		}
		cursor = next
		if cursor == 0 {
			break
		}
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

	http.HandleFunc("/stats", withAccessLog(handleStats))

	log.Printf("Server running on port 8090, logging to %s", logFilePath)
	log.Fatal(http.ListenAndServe(":8090", nil))
}
