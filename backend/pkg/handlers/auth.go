package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"social-network/backend/pkg/models"
)

type AuthHandler struct {
	DB *sql.DB
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		FirstName   string `json:"first_name"`
		LastName    string `json:"last_name"`
		DateOfBirth string `json:"date_of_birth,omitempty"`
		Avatar      string `json:"avatar,omitempty"`
		Nickname    string `json:"nickname,omitempty"`
		AboutMe     string `json:"about_me,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	hashed, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	user := models.User{
		ID:          uuid.New().String(),
		Email:       input.Email,
		Password:    string(hashed),
		FirstName:   input.FirstName,
		LastName:    input.LastName,
		DateOfBirth: input.DateOfBirth,
		Avatar:      input.Avatar,
		Nickname:    input.Nickname,
		AboutMe:     input.AboutMe,
	}
	_, err := h.DB.Exec("INSERT INTO users (id,email,password,first_name,last_name,date_of_birth,avatar,nickname,about_me) VALUES (?,?,?,?,?,?,?,?,?)",
		user.ID, user.Email, user.Password, user.FirstName, user.LastName, user.DateOfBirth, user.Avatar, user.Nickname, user.AboutMe)
	if err != nil {
		http.Error(w, "Email exists", http.StatusConflict)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: user.ID, Path: "/", MaxAge: 86400, HttpOnly: true})
	json.NewEncoder(w).Encode(user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	var user models.User
	err := h.DB.QueryRow("SELECT id,email,password,first_name,last_name,date_of_birth,avatar,nickname,about_me,is_public,created_at FROM users WHERE email=?", input.Email).Scan(
		&user.ID, &user.Email, &user.Password, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.Avatar, &user.Nickname, &user.AboutMe, &user.IsPublic, &user.CreatedAt)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: user.ID, Path: "/", MaxAge: 86400, HttpOnly: true})
	json.NewEncoder(w).Encode(user)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	w.WriteHeader(http.StatusOK)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	var user models.User
	err := h.DB.QueryRow("SELECT id,email,first_name,last_name,date_of_birth,avatar,nickname,about_me,is_public,created_at FROM users WHERE id=?", userID).Scan(
		&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.Avatar, &user.Nickname, &user.AboutMe, &user.IsPublic, &user.CreatedAt)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(user)
}

func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	var input struct {
		FirstName   string `json:"first_name"`
		LastName    string `json:"last_name"`
		DateOfBirth string `json:"date_of_birth"`
		Avatar      string `json:"avatar"`
		Nickname    string `json:"nickname"`
		AboutMe     string `json:"about_me"`
		IsPublic    *bool  `json:"is_public"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	query := "UPDATE users SET first_name=?,last_name=?,date_of_birth=?,avatar=?,nickname=?,about_me=?"
	args := []interface{}{input.FirstName, input.LastName, input.DateOfBirth, input.Avatar, input.Nickname, input.AboutMe}
	if input.IsPublic != nil {
		query += ",is_public=?"
		args = append(args, *input.IsPublic)
	}
	args = append(args, userID)
	h.DB.Exec(query+" WHERE id=?", args...)
	w.WriteHeader(http.StatusOK)
}