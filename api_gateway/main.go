package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type News struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	PubTime int64  `json:"pub_time"`
	Link    string `json:"link"`
}

type Comment struct {
	ID      int    `json:"id"`
	NewsID  int    `json:"news_id"`
	Content string `json:"content"`
	PubTime int64  `json:"pub_time"`
}

type NewsDetail struct {
	News     News      `json:"news"`
	Comments []Comment `json:"comments"`
}

type Pagination struct {
	TotalPages   int `json:"total_pages"`
	CurrentPage  int `json:"current_page"`
	ItemsPerPage int `json:"items_per_page"`
	TotalItems   int `json:"total_items"`
}

type NewsResponse struct {
	News       []News     `json:"news"`
	Pagination Pagination `json:"pagination"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func main() {
	r := mux.NewRouter()

	// Middleware для request_id
	r.Use(requestIDMiddleware)
	r.Use(loggingMiddleware)

	// Обработчики
	r.HandleFunc("/news", getNewsList).Methods("GET")
	r.HandleFunc("/news/filter", getFilteredNews).Methods("GET")
	r.HandleFunc("/news/{id}", getNewsDetail).Methods("GET")
	r.HandleFunc("/news/{id}/comments", addComment).Methods("POST")

	log.Println("API Gateway запущен на :8080")
	http.ListenAndServe(":8080", r)
}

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

func (lw *loggingResponseWriter) WriteHeader(code int) {
	lw.statusCode = code
	lw.ResponseWriter.WriteHeader(code)
}

func generateRequestID() string {
	return uuid.New().String()[:6]
}

func getNewsList(w http.ResponseWriter, r *http.Request) {
	requestID := r.Context().Value("request_id").(string)
	page := getIntParam(r, "page", 1)
	search := r.URL.Query().Get("s")

	// Запрос к сервису новостей
	news, pagination, err := fetchNewsFromService(page, search, requestID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, NewsResponse{
		News:       news,
		Pagination: pagination,
	})
}

func getFilteredNews(w http.ResponseWriter, r *http.Request) {
	// Аналогично getNewsList, но с дополнительными параметрами фильтрации
	getNewsList(w, r)
}

func getNewsDetail(w http.ResponseWriter, r *http.Request) {
	requestID := r.Context().Value("request_id").(string)
	vars := mux.Vars(r)
	newsID := getIntParamFromVars(vars, "id", 0)

	if newsID == 0 {
		respondWithError(w, http.StatusBadRequest, "Invalid news ID")
		return
	}

	var news News
	var comments []Comment
	var newsErr, commentsErr error

	var wg sync.WaitGroup
	wg.Add(2)

	// Асинхронные запросы
	go func() {
		defer wg.Done()
		news, newsErr = fetchSingleNews(newsID, requestID)
	}()

	go func() {
		defer wg.Done()
		comments, commentsErr = fetchComments(newsID, requestID)
	}()

	wg.Wait()

	if newsErr != nil {
		respondWithError(w, http.StatusInternalServerError, newsErr.Error())
		return
	}
	if commentsErr != nil {
		respondWithError(w, http.StatusInternalServerError, commentsErr.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, NewsDetail{
		News:     news,
		Comments: comments,
	})
}

func addComment(w http.ResponseWriter, r *http.Request) {
	requestID := r.Context().Value("request_id").(string)
	vars := mux.Vars(r)
	newsID := getIntParamFromVars(vars, "id", 0)

	var comment struct {
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&comment); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Проверка цензуры
	if err := checkCensorship(comment.Content, requestID); err != nil {
		respondWithError(w, http.StatusBadRequest, "Comment rejected by censorship service")
		return
	}

	// Создание комментария
	if err := createComment(newsID, comment.Content, requestID); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, map[string]string{"status": "created"})
}

// Вспомогательные функции
func getIntParam(r *http.Request, key string, defaultValue int) int {
	valueStr := r.URL.Query().Get(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

func getIntParamFromVars(vars map[string]string, key string, defaultValue int) int {
	valueStr, exists := vars[key]
	if !exists {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

func fetchNewsFromService(page int, search, requestID string) ([]News, Pagination, error) {
	// Формируем URL с параметрами
	url := fmt.Sprintf("http://localhost:8081/news?page=%d", page)
	if search != "" {
		url += fmt.Sprintf("&s=%s", search)
	}

	// Создаем запрос с контекстом и request_id
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, Pagination{}, err
	}

	// Добавляем заголовок с request_id
	req.Header.Set("X-Request-ID", requestID)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, Pagination{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, Pagination{}, fmt.Errorf("news service returned status: %d", resp.StatusCode)
	}

	// Читаем и парсим ответ
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, Pagination{}, err
	}

	var response struct {
		News       []News     `json:"news"`
		Pagination Pagination `json:"pagination"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, Pagination{}, err
	}

	return response.News, response.Pagination, nil
}

func fetchSingleNews(newsID int, requestID string) (News, error) {
	url := fmt.Sprintf("http://localhost:8081/news/%d", newsID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return News{}, err
	}

	req.Header.Set("X-Request-ID", requestID)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return News{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return News{}, fmt.Errorf("news service returned status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return News{}, err
	}

	var news News
	if err := json.Unmarshal(body, &news); err != nil {
		return News{}, err
	}

	return news, nil
}

func fetchComments(newsID int, requestID string) ([]Comment, error) {
	url := fmt.Sprintf("http://localhost:8082/comments/%d", newsID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Request-ID", requestID)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("comments service returned status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var comments []Comment
	if err := json.Unmarshal(body, &comments); err != nil {
		return nil, err
	}

	return comments, nil
}

func checkCensorship(content, requestID string) error {
	url := "http://localhost:8083/check"

	// Подготавливаем тело запроса
	requestBody := map[string]string{"content": content}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", requestID)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("censorship service rejected content with status: %d", resp.StatusCode)
	}

	return nil
}

func createComment(newsID int, content, requestID string) error {
	url := "http://localhost:8082/comments"

	// Подготавливаем тело запроса
	requestBody := map[string]interface{}{
		"news_id": newsID,
		"content": content,
	}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", requestID)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("comments service returned status: %d", resp.StatusCode)
	}

	return nil
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	if payload != nil {
		response, err := json.Marshal(payload)
		if err != nil {
			// Если ошибка маршалинга, отправляем ошибку
			w.WriteHeader(http.StatusInternalServerError)
			errorResponse := map[string]string{"error": "Internal server error"}
			json.NewEncoder(w).Encode(errorResponse)
			return
		}
		w.Write(response)
	}
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, ErrorResponse{Error: message})
}
