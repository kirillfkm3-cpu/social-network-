.PHONY: up down logs backend-frontend

up:
	@echo "🚀 Запускаем социальную сеть..."
	@docker-compose up -d --build
	@echo "✅ Готово!"
	@echo "🔗 Frontend: http://localhost:5173"
	@echo "🔗 Backend API: http://localhost:8080"
	@echo "🔗 Открой в браузере: 👉 http://localhost:5173 👈"

down:
	@docker-compose down

logs:
	@docker-compose logs -f

backend-frontend:
	@cd backend && go mod tidy && go run cmd/server/main.go &
	@cd frontend && npm install && npm run dev