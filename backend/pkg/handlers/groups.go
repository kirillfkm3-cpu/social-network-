package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
	"github.com/google/uuid"
	"social-network/backend/pkg/models"
)

type GroupHandler struct {
	DB *sql.DB
}

func (h *GroupHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	group := models.Group{
		ID:          uuid.New().String(),
		CreatorID:   userID,
		Title:       input.Title,
		Description: input.Description,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	h.DB.Exec("INSERT INTO groups (id,creator_id,title,description) VALUES (?,?,?,?)", group.ID, group.CreatorID, group.Title, group.Description)
	h.DB.Exec("INSERT INTO group_members (id,group_id,user_id,role) VALUES (?,?,?,?)", uuid.New().String(), group.ID, userID, "admin")
	json.NewEncoder(w).Encode(group)
}

func (h *GroupHandler) GetGroups(w http.ResponseWriter, r *http.Request) {
	rows, _ := h.DB.Query("SELECT id,creator_id,title,description,created_at FROM groups")
	defer rows.Close()
	var groups []models.Group
	for rows.Next() {
		var g models.Group
		rows.Scan(&g.ID, &g.CreatorID, &g.Title, &g.Description, &g.CreatedAt)
		groups = append(groups, g)
	}
	json.NewEncoder(w).Encode(groups)
}

func (h *GroupHandler) JoinGroup(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	groupID := r.PathValue("id")
	h.DB.Exec("INSERT OR IGNORE INTO group_members (id,group_id,user_id) VALUES (?,?,?)", uuid.New().String(), groupID, userID)
	w.WriteHeader(http.StatusOK)
}

func (h *GroupHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		EventTime   string `json:"event_time"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	event := models.Event{
		ID:          uuid.New().String(),
		GroupID:     groupID,
		Title:       input.Title,
		Description: input.Description,
		EventTime:   input.EventTime,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	h.DB.Exec("INSERT INTO events (id,group_id,title,description,event_time) VALUES (?,?,?,?,?)", event.ID, event.GroupID, event.Title, event.Description, event.EventTime)
	json.NewEncoder(w).Encode(event)
}

func (h *GroupHandler) RespondEvent(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("id")
	userID := r.Context().Value("userID").(string)
	var input struct {
		Response string `json:"response"`
	}
	json.NewDecoder(r.Body).Decode(&input)
	h.DB.Exec("INSERT OR REPLACE INTO event_responses (id,event_id,user_id,response) VALUES (?,?,?,?)", uuid.New().String(), eventID, userID, input.Response)
	w.WriteHeader(http.StatusOK)
}