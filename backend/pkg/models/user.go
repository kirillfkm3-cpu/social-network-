package models

type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Password     string `json:"-"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	DateOfBirth  string `json:"date_of_birth,omitempty"`
	Avatar       string `json:"avatar,omitempty"`
	Nickname     string `json:"nickname,omitempty"`
	AboutMe      string `json:"about_me,omitempty"`
	IsPublic     bool   `json:"is_public"`
	CreatedAt    string `json:"created_at"`
}

type UserSafe struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	DateOfBirth  string `json:"date_of_birth,omitempty"`
	Avatar       string `json:"avatar,omitempty"`
	Nickname     string `json:"nickname,omitempty"`
	AboutMe      string `json:"about_me,omitempty"`
	IsPublic     bool   `json:"is_public"`
	CreatedAt    string `json:"created_at"`
}