package models

type Group struct {
	ID          string `json:"id"`
	CreatorID   string `json:"creator_id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"created_at"`
}

type GroupMember struct {
	ID       string   `json:"id"`
	GroupID  string   `json:"group_id"`
	UserID   string   `json:"user_id"`
	Role     string   `json:"role"`
	JoinedAt string   `json:"joined_at"`
	User     UserSafe `json:"user"`
}

type Event struct {
	ID          string `json:"id"`
	GroupID     string `json:"group_id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	EventTime   string `json:"event_time"`
	CreatedAt   string `json:"created_at"`
}