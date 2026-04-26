package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	gws "github.com/gorilla/websocket"
	"social-network/backend/pkg/models"
	ws "social-network/backend/pkg/websocket"
)

type ChatHandler struct {
	DB  *sql.DB
	Hub *ws.Hub
}

var upgrader = gws.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func (h *ChatHandler) WS(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	conn, _ := upgrader.Upgrade(w, r, nil)
	client := &ws.Client{UserID: userID, Conn: conn, Send: make(chan []byte, 256)}
	h.Hub.Register <- client
	go h.writePump(client)
	go h.readPump(client)
}

func (h *ChatHandler) writePump(client *ws.Client) {
	defer func() { client.Conn.Close(); h.Hub.Unregister <- client }()
	for message := range client.Send {
		client.Conn.WriteMessage(gws.TextMessage, message)
	}
}

func (h *ChatHandler) readPump(client *ws.Client) {
	defer func() { client.Conn.Close(); h.Hub.Unregister <- client }()
	for {
		_, msg, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}
		var m struct {
			RecipientID string `json:"recipient_id"`
			GroupID     string `json:"group_id"`
			Content     string `json:"content"`
		}
		json.Unmarshal(msg, &m)
		message := models.Message{
			ID:          uuid.New().String(),
			SenderID:    client.UserID,
			RecipientID: m.RecipientID,
			GroupID:     m.GroupID,
			Content:     m.Content,
			CreatedAt:   time.Now().Format(time.RFC3339),
		}
		h.DB.Exec("INSERT INTO messages (id,sender_id,recipient_id,group_id,content) VALUES (?,?,?,?,?)",
			message.ID, message.SenderID, message.RecipientID, message.GroupID, message.Content)
		if m.RecipientID != "" {
			h.Hub.SendToUser(m.RecipientID, msg)
		}
		if m.GroupID != "" {
			h.Hub.SendToGroup(m.GroupID, msg)
		}
	}
}

func (h *ChatHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	otherID := r.PathValue("id")
	rows, _ := h.DB.Query(`SELECT m.id,m.sender_id,m.recipient_id,m.content,m.created_at,
		u.email,u.first_name,u.last_name,u.avatar
		FROM messages m JOIN users u ON m.sender_id=u.id 
		WHERE (m.sender_id=? AND m.recipient_id=?) OR (m.sender_id=? AND m.recipient_id=?) ORDER BY m.created_at`,
		userID, otherID, otherID, userID)
	defer rows.Close()
	var msgs []models.Message
	for rows.Next() {
		var m models.Message
		var s models.UserSafe
		rows.Scan(&m.ID, &m.SenderID, &m.RecipientID, &m.Content, &m.CreatedAt,
			&s.Email, &s.FirstName, &s.LastName, &s.Avatar)
		m.Sender = s
		msgs = append(msgs, m)
	}
	json.NewEncoder(w).Encode(msgs)
}