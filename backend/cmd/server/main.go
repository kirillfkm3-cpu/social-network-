package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"social-network/backend/pkg/db/sqlite"
	"social-network/backend/pkg/handlers"
	"social-network/backend/pkg/middleware"
	ws "social-network/backend/pkg/websocket"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/social.db"
	}

	os.MkdirAll("./data", 0755)
	os.MkdirAll("./uploads", 0755)

	if err := sqlite.Migrate(dbPath, "file://pkg/db/migrations/sqlite"); err != nil {
		log.Printf("⚠️ Migration warning: %v", err)
	}

	db, err := sqlite.Connect(dbPath)
	if err != nil {
		log.Fatalf("❌ Database connection failed: %v", err)
	}
	defer db.Close()

	hub := ws.NewHub()
	go hub.Run()

	auth := &handlers.AuthHandler{DB: db}
	users := &handlers.UserHandler{DB: db}
	posts := &handlers.PostHandler{DB: db}
	groups := &handlers.GroupHandler{DB: db}
	chat := &handlers.ChatHandler{DB: db, Hub: hub}
	notif := &handlers.NotificationHandler{DB: db}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/register", auth.Register)
	mux.HandleFunc("POST /api/login", auth.Login)
	mux.HandleFunc("POST /api/logout", auth.Logout)
	mux.Handle("GET /api/me", middleware.AuthMiddleware(http.HandlerFunc(auth.Me)))
	mux.Handle("PUT /api/me", middleware.AuthMiddleware(http.HandlerFunc(auth.UpdateProfile)))

	mux.HandleFunc("GET /api/users/{id}", users.GetUser)
	mux.Handle("POST /api/users/{id}/follow", middleware.AuthMiddleware(http.HandlerFunc(users.Follow)))
	mux.Handle("DELETE /api/users/{id}/follow", middleware.AuthMiddleware(http.HandlerFunc(users.Unfollow)))
	mux.Handle("POST /api/users/{id}/accept", middleware.AuthMiddleware(http.HandlerFunc(users.AcceptFollow)))
	mux.HandleFunc("GET /api/users/{id}/followers", users.GetFollowers)

	mux.Handle("POST /api/posts", middleware.AuthMiddleware(http.HandlerFunc(posts.CreatePost)))
	mux.Handle("GET /api/posts", middleware.AuthMiddleware(http.HandlerFunc(posts.GetPosts)))
	mux.Handle("POST /api/posts/{id}/comments", middleware.AuthMiddleware(http.HandlerFunc(posts.AddComment)))

	mux.Handle("POST /api/groups", middleware.AuthMiddleware(http.HandlerFunc(groups.CreateGroup)))
	mux.Handle("GET /api/groups", middleware.AuthMiddleware(http.HandlerFunc(groups.GetGroups)))
	mux.Handle("POST /api/groups/{id}/join", middleware.AuthMiddleware(http.HandlerFunc(groups.JoinGroup)))
	mux.Handle("POST /api/groups/{id}/events", middleware.AuthMiddleware(http.HandlerFunc(groups.CreateEvent)))
	mux.Handle("POST /api/events/{id}/respond", middleware.AuthMiddleware(http.HandlerFunc(groups.RespondEvent)))

	mux.HandleFunc("GET /api/chat/{id}", chat.GetMessages)
	mux.HandleFunc("GET /api/ws", middleware.AuthMiddleware(http.HandlerFunc(chat.WS)).ServeHTTP)

	mux.Handle("GET /api/notifications", middleware.AuthMiddleware(http.HandlerFunc(notif.GetNotifications)))
	mux.Handle("POST /api/notifications/read", middleware.AuthMiddleware(http.HandlerFunc(notif.MarkRead)))

	handler := middleware.CORS(mux)

	fmt.Println("🚀 Server running at http://localhost:8080")
	fmt.Println("🔗 Frontend: http://localhost:5173")
	fmt.Println("🔗 Открой в браузере: 👉 http://localhost:5173 👈")

	log.Fatal(http.ListenAndServe(":8080", handler))
}