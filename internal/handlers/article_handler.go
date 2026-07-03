package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"go-article-microservice/internal/models"
	"go-article-microservice/internal/services"
)

type ArticleHandler struct {
	service *services.ArticleService
}

func NewArticleHandler(service *services.ArticleService) *ArticleHandler {
	return &ArticleHandler{service: service}
}

type Response struct {
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message"`
	Limit   int         `json:"limit,omitempty"`
	Offset  int         `json:"offset,omitempty"`
	Total   int         `json:"total,omitempty"`
}

type ErrorResponse struct {
	Message string      `json:"message"`
	Errors  interface{} `json:"errors,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *ArticleHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/article", h.handleArticle)
	mux.HandleFunc("/article/", h.handleArticleWithID)
}

func (h *ArticleHandler) handleArticle(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createArticle(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Message: "Method not allowed"})
	}
}

func (h *ArticleHandler) handleArticleWithID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/article/")
	parts := strings.Split(path, "/")

	if len(parts) == 2 {
		// /article/{limit}/{offset}
		if r.Method == http.MethodGet {
			h.listArticles(w, r, parts[0], parts[1])
			return
		}
	} else if len(parts) == 1 {
		// /article/{id}
		id, err := strconv.Atoi(parts[0])
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: "Invalid article ID"})
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.getArticle(w, r, id)
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			h.updateArticle(w, r, id)
		case http.MethodDelete:
			h.deleteArticle(w, r, id)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Message: "Method not allowed"})
		}
		return
	}

	writeJSON(w, http.StatusNotFound, ErrorResponse{Message: "Not found"})
}

func (h *ArticleHandler) createArticle(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title    string `json:"title"`
		Content  string `json:"content"`
		Category string `json:"category"`
		Status   string `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: "Invalid JSON body"})
		return
	}

	article, err := h.service.CreateArticle(req.Title, req.Content, req.Category, req.Status)
	if err != nil {
		if validationErrors, ok := err.(models.ValidationErrors); ok {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: "Validation failed", Errors: validationErrors})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Message: "Failed to create article"})
		return
	}

	writeJSON(w, http.StatusCreated, Response{Data: article, Message: "Article created successfully"})
}

func (h *ArticleHandler) getArticle(w http.ResponseWriter, r *http.Request, id int) {
	article, err := h.service.GetArticle(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Message: "Article not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Message: "Failed to get article"})
		return
	}

	writeJSON(w, http.StatusOK, Response{Data: article, Message: "Article retrieved successfully"})
}

func (h *ArticleHandler) listArticles(w http.ResponseWriter, r *http.Request, limitStr, offsetStr string) {
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	articles, total, err := h.service.ListArticles(limit, offset)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Message: "Failed to list articles"})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Data:    articles,
		Message: "Articles retrieved successfully",
		Limit:   limit,
		Offset:  offset,
		Total:   total,
	})
}

func (h *ArticleHandler) updateArticle(w http.ResponseWriter, r *http.Request, id int) {
	var req struct {
		Title    string `json:"title"`
		Content  string `json:"content"`
		Category string `json:"category"`
		Status   string `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: "Invalid JSON body"})
		return
	}

	article, err := h.service.UpdateArticle(id, req.Title, req.Content, req.Category, req.Status)
	if err != nil {
		if validationErrors, ok := err.(models.ValidationErrors); ok {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Message: "Validation failed", Errors: validationErrors})
			return
		}
		if strings.Contains(err.Error(), "not found") {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Message: "Article not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Message: "Failed to update article"})
		return
	}

	writeJSON(w, http.StatusOK, Response{Data: article, Message: "Article updated successfully"})
}

func (h *ArticleHandler) deleteArticle(w http.ResponseWriter, r *http.Request, id int) {
	if err := h.service.DeleteArticle(id); err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Message: "Article not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Message: "Failed to delete article"})
		return
	}

	writeJSON(w, http.StatusOK, Response{Message: "Article deleted successfully"})
}
