package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"github.com/google/uuid"
	"social-network/backend/pkg/models"
)

type UserHandler struct {
	DB *sql.DB
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("id")
	var user models.User
	err := h.DB.QueryRow("SELECT id,email,first_name,last_name,date_of_birth,avatar,nickname,about_me,is_public,created_at FROM users WHERE id=?", userID).Scan(
		&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.Avatar, &user.Nickname, &user.AboutMe, &user.IsPublic, &user.CreatedAt)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) Follow(w http.ResponseWriter, r *http.Request) {
	followerID := r.Context().Value("userID").(string)
	followingID := r.PathValue("id")
	var target models.User
	h.DB.QueryRow("SELECT is_public FROM users WHERE id=?", followingID).Scan(&target.IsPublic)
	status := "pending"
	if target.IsPublic {
		status = "accepted"
	}
	id := uuid.New().String()
	h.DB.Exec("INSERT OR IGNORE INTO followers (id,follower_id,following_id,status) VALUES (?,?,?,?)", id, followerID, followingID, status)
	if status == "accepted" {
		h.createNotification(followingID, "follow", "New follower", followerID)
	} else {
		h.createNotification(followingID, "follow_request", "Follow request", followerID)
	}
	w.WriteHeader(http.StatusOK)
}

func (h *UserHandler) Unfollow(w http.ResponseWriter, r *http.Request) {
	followerID := r.Context().Value("userID").(string)
	followingID := r.PathValue("id")
	h.DB.Exec("DELETE FROM followers WHERE follower_id=? AND following_id=?", followerID, followingID)
	w.WriteHeader(http.StatusOK)
}

func (h *UserHandler) AcceptFollow(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	followerID := r.PathValue("id")
	h.DB.Exec("UPDATE followers SET status='accepted' WHERE follower_id=? AND following_id=?", followerID, userID)
	h.createNotification(followerID, "follow_accepted", "Your follow request was accepted", userID)
	w.WriteHeader(http.StatusOK)
}

func (h *UserHandler) GetFollowers(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("id")
	rows, _ := h.DB.Query("SELECT u.id,u.email,u.first_name,u.last_name,u.avatar,u.nickname FROM users u JOIN followers f ON u.id=f.follower_id WHERE f.following_id=? AND f.status='accepted'", userID)
	defer rows.Close()
	var users []models.UserSafe
	for rows.Next() {
		var u models.UserSafe
		rows.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Avatar, &u.Nickname)
		users = append(users, u)
	}
	json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) createNotification(userID, ntype, title, data string) {
	id := uuid.New().String()
	h.DB.Exec("INSERT INTO notifications (id,user_id,type,title,message,data) VALUES (?,?,?,?,?,?)", id, userID, ntype, title, title, data)
}