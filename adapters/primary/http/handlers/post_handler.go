package handlers

import (
	"1337b04rd/domain/entities"
	service "1337b04rd/domain/services"
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type PostHandler struct {
	postService *service.PostService
	tmpl        *template.Template
}

func NewPostHandler(postService *service.PostService) *PostHandler {
	tmpl := template.Must(template.ParseFiles("web/catalog.html"))
	return &PostHandler{
		postService: postService,
		tmpl:        tmpl,
	}
}

type createPostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		slog.Error("Invalid method", "method", r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sessionVal := r.Context().Value("session")
	session, ok := sessionVal.(*entities.Session)
	if !ok || session == nil {
		slog.Error("No session in context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req createPostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Failed to parse JSON", "error", err)
		http.Error(w, "Bad request: invalid JSON", http.StatusBadRequest)
		return
	}

	post := &entities.Post{
		ID:            uuid.NewString(),
		Title:         req.Title,
		Content:       req.Content,
		UserSessionID: session.ID,
		AvatarURL:     session.AvatarURL,
		Username:      getUsername(session),
		CreatedAt:     time.Now(),
	}
	if err := h.postService.CreatePost(r.Context(), post); err != nil {
		slog.Error("Failed to create post", "error", err)
		http.Error(w, "Failed to create post: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]string{"message": "Post created", "post_id": post.ID}); err != nil {
		slog.Error("Failed to encode response", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (h *PostHandler) Catalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		slog.Error("Invalid method", "method", r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	posts, err := h.postService.List(r.Context())
	if err != nil {
		slog.Error("Failed to fetch posts", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	data := struct {
		Posts []*entities.Post
	}{Posts: posts}
	slog.Info("Rendering catalog", "post_count", len(posts), "posts", fmt.Sprintf("%+v", posts))

	if err := h.tmpl.ExecuteTemplate(w, "catalog.html", data); err != nil {
		slog.Error("Failed to render catalog template", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// util method
func getUsername(s *entities.Session) string {
	if s.CustomUsername != nil {
		return *s.CustomUsername
	}
	return s.CharacterName
}
