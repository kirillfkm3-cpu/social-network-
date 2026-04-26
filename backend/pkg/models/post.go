package models

type Post struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content,omitempty"`
	Image     string    `json:"image,omitempty"`
	Privacy   string    `json:"privacy"`
	CreatedAt string    `json:"created_at"`
	User      UserSafe  `json:"user"`
	Comments  []Comment `json:"comments,omitempty"`
}

type Comment struct {
	ID        string   `json:"id"`
	PostID    string   `json:"post_id"`
	UserID    string   `json:"user_id"`
	Content   string   `json:"content"`
	Image     string   `json:"image,omitempty"`
	CreatedAt string   `json:"created_at"`
	User      UserSafe `json:"user"`
}