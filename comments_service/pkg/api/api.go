package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"comments/pkg/storage"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type API struct {
	db *storage.DB
	r  *mux.Router
}

func New(db *storage.DB) *API {
	a := API{db: db, r: mux.NewRouter()}
	a.endpoints()
	return &a
}

func (api *API) Router() *mux.Router {
	return api.r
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

func (api *API) endpoints() {
	api.r.Use(requestIDMiddleware)
	api.r.Use(loggingMiddleware)

	api.r.HandleFunc("/comments/{news_id}", api.getComments).Methods("GET")
	api.r.HandleFunc("/comments", api.createComment).Methods("POST")
}

func (api *API) getComments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	newsID, _ := strconv.Atoi(vars["news_id"])

	comments, err := api.db.CommentsByNewsID(newsID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(comments)
}

func (api *API) createComment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var comment struct {
		NewsID  int    `json:"news_id"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&comment); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err := api.db.CreateComment(comment.NewsID, comment.Content, time.Now().Unix())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created"})
}

// Middleware аналогично другим сервисам
