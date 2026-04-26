package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
	"github.com/google/uuid"
	"social-network/backend/pkg/models"
)

type PostHandler struct {
	DB *sql.DB
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	var input struct {
		Content string `json:"content"`
		Image   string `json:"image"`
		Privacy string `json:"privacy"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	post := models.Post{
		ID:        uuid.New().String(),
		UserID:    userID,
		Content:   input.Content,
		Image:     input.Image,
		Privacy:   input.Privacy,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	h.DB.Exec("INSERT INTO posts (id,user_id,content,image,privacy) VALUES (?,?,?,?,?)", post.ID, post.UserID, post.Content, post.Image, post.Privacy)
	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) GetPosts(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	rows, _ := h.DB.Query(`SELECT p.id,p.user_id,p.content,p.image,p.privacy,p.created_at,
		u.email,u.first_name,u.last_name,u.avatar,u.nickname,u.about_me,u.is_public
		FROM posts p JOIN users u ON p.user_id=u.id 
		WHERE p.privacy='public' OR (p.privacy='almost_private' AND EXISTS(
			SELECT 1 FROM followers WHERE follower_id=? AND following_id=p.user_id AND status='accepted'
		)) OR p.user_id=? ORDER BY p.created_at DESC`, userID, userID)
	defer rows.Close()
	var posts []models.Post
	for rows.Next() {
		var p models.Post
		var u models.UserSafe
		rows.Scan(&p.ID, &p.UserID, &p.Content, &p.Image, &p.Privacy, &p.CreatedAt,
			&u.Email, &u.FirstName, &u.LastName, &u.Avatar, &u.Nickname, &u.AboutMe, &u.IsPublic)
		p.User = u
		posts = append(posts, p)
	}
	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	postID := r.PathValue("id")
	var input struct {
		Content string `json:"content"`
		Image   string `json:"image"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	comment := models.Comment{
		ID:        uuid.New().String(),
		PostID:    postID,
		UserID:    userID,
		Content:   input.Content,
		Image:     input.Image,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	h.DB.Exec("INSERT INTO comments (id,post_id,user_id,content,image) VALUES (?,?,?,?,?)", comment.ID, comment.PostID, comment.UserID, comment.Content, comment.Image)
	json.NewEncoder(w).Encode(comment)
}