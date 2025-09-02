APP_NAME = node-red
PASSWORD = admin123

pass:
	@echo "🔐 Generating bcrypt hash for: $(PASSWORD)"
	@HASH=$$(go run bcrypt.go $(PASSWORD)); \
	echo "$$HASH"; \
	echo "📋 Please copy this hash into node-red-settings.js"; \
	xdg-open node-red-settings.js >/dev/null 2>&1 || true

up: 
	@echo "🚀 Starting $(APP_NAME)..."
	docker compose up --force-recreate -d --build
	@echo "✅ $(APP_NAME) is running."
