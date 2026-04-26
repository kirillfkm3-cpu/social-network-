package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"social-network/backend/pkg/models"
)

type NotificationHandler struct {
	DB *sql.DB
}

func (h *NotificationHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	rows, _ := h.DB.Query("SELECT id,user_id,type,title,message,data,is_read,created_at FROM notifications WHERE user_id=? ORDER BY created_at DESC", userID)
	defer rows.Close()
	var notifs []models.Notification
	for rows.Next() {
		var n models.Notification
		rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Message, &n.Data, &n.IsRead, &n.CreatedAt)
		notifs = append(notifs, n)
	}
	json.NewEncoder(w).Encode(notifs)
}

func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	h.DB.Exec("UPDATE notifications SET is_read=1 WHERE user_id=?", userID)
	w.WriteHeader(http.StatusOK)
}