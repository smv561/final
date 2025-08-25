package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()
	r.Use(requestIDMiddleware)
	r.Use(loggingMiddleware)

	r.HandleFunc("/check", checkCensorship).Methods("POST")

	log.Println("Censorship service запущен на :8083")
	http.ListenAndServe(":8083", r)
}

// NEW_MY
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.URL.Query().Get("request_id")
		if requestID == "" {
			requestID = generateRequestID()
		}
		ctx := context.WithValue(r.Context(), "request_id", requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lw := &loggingResponseWriter{ResponseWriter: w}

		next.ServeHTTP(lw, r)

		requestID := r.Context().Value("request_id").(string)
		log.Printf("request_id=%s ip=%s method=%s path=%s status=%d duration=%s",
			requestID, r.RemoteAddr, r.Method, r.URL.Path, lw.statusCode, time.Since(start))
	})
}

func generateRequestID() string {
	return uuid.New().String()[:6]
}

func (lw *loggingResponseWriter) WriteHeader(code int) {
	lw.statusCode = code
	lw.ResponseWriter.WriteHeader(code)
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

//NEW_my

func checkCensorship(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Простая проверка на запрещенные слова
	forbiddenWords := []string{"qwerty", "asdfgh", "zxcvbn"}
	for _, word := range forbiddenWords {
		if strings.Contains(strings.ToLower(request.Content), word) {
			http.Error(w, "Content contains forbidden words", http.StatusBadRequest)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "approved"})
}

// Middleware аналогично другим сервисам
