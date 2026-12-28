SHELL := /bin/bash
ENV := set -a; . ./.env; set +a;

# Start the shop at http://localhost:8084 (admin: /admin)
run: db
	$(ENV) go run .

# Start only the database
db:
	docker compose up -d --wait db

# First-time setup: fill an empty database and upload the site's pictures to Backblaze
import: db
	$(ENV) go run . import

# Forgot the admin password? This goes back to ADMIN_TOKEN from .env
reset-password: db
	$(ENV) go run . reset-password

# Database and shop together, for a server
up:
	docker compose --profile server up -d --build

# Tests use their own database, "alpona_test", which is emptied every time
test: db
	@docker compose exec -T db createdb -U alpona alpona_test 2>/dev/null || true
	$(ENV) TEST_DATABASE_URL="$${DATABASE_URL%/*}/alpona_test" go test -race ./...
	go vet ./...

.PHONY: run db import reset-password up test
