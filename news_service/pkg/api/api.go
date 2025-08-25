package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"News/pkg/storage"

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

func (api *API) endpoints() {
	api.r.Use(requestIDMiddleware)
	api.r.Use(loggingMiddleware)

	api.r.HandleFunc("/news", api.newsList).Methods("GET")
	api.r.HandleFunc("/news/{id}", api.newsDetail).Methods("GET")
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
		lw := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(lw, r)

		requestID := r.Context().Value("request_id").(string)

		log.Printf("request_id=%s ip=%s method=%s path=%s status=%d duration=%s",
			requestID, r.RemoteAddr, r.Method, r.URL.Path, lw.statusCode, time.Since(start))
	})
}

func generateRequestID() string {
	return uuid.New().String()[:6]
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lw *loggingResponseWriter) WriteHeader(code int) {
	lw.statusCode = code
	lw.ResponseWriter.WriteHeader(code)
}

//NEW_my

func (api *API) newsList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page <= 0 {
		page = 1
	}

	search := r.URL.Query().Get("s")
	itemsPerPage := 15

	// Получение общего количества
	total, err := api.db.NewsCount(search)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Расчет пагинации
	totalPages := (total + itemsPerPage - 1) / itemsPerPage
	if totalPages == 0 {
		totalPages = 1
	}
	offset := (page - 1) * itemsPerPage

	// Получение новостей
	news, err := api.db.NewsWithFilter(search, offset, itemsPerPage)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"news": news,
		"pagination": map[string]interface{}{
			"total_pages":    totalPages,
			"current_page":   page,
			"items_per_page": itemsPerPage,
			"total_items":    total,
		},
	}

	json.NewEncoder(w).Encode(response)
}

func (api *API) newsDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	news, err := api.db.NewsByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(news)
}

// Middleware функции аналогично API Gateway
