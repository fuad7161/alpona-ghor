SHELL := /bin/bash
ENV := set -a; . ./.env; set +a;

# Start the shop at http://localhost:8084 (admin: /admin)
run:
	$(ENV) go run .

# Start the local database (for tests)
db:
	docker compose up -d --wait db

# First-time setup: fill an empty database and upload the site's pictures to Backblaze
import:
	$(ENV) go run . import

# Forgot the admin password? This goes back to ADMIN_TOKEN from .env
reset-password:
	$(ENV) go run . reset-password

# Run the shop in Docker, for a server
up:
	docker compose up -d --build app

# Tests use their own database, "alpona_test", which is emptied every time
test: db
	@docker compose exec -T db createdb -U alpona alpona_test 2>/dev/null || true
	$(ENV) TEST_DATABASE_URL="postgres://alpona:local-only@127.0.0.1:5439/alpona_test" go test -race ./...
	go vet ./...

# One time: copy the content of the local database to the empty one in DATABASE_URL.
# It is all or nothing, and stops if there is content there already.
move-to-supabase: db
	@$(ENV) case "$$DATABASE_URL" in *127.0.0.1*|*localhost*) echo "Put the Supabase address in DATABASE_URL in .env first"; exit 1;; esac; \
	set -eo pipefail; export DATABASE_URL; go run . migrate; \
	docker compose exec -T db pg_dump -U alpona --data-only --exclude-table=sessions --exclude-table=migrations alpona \
	| sed '/^SET transaction_timeout/d' \
	| docker compose exec -T -e DATABASE_URL db sh -c 'psql -q -o /dev/null -v ON_ERROR_STOP=1 --single-transaction "$$DATABASE_URL"' \
	&& echo "Done. Start the shop with: make run"

.PHONY: move-to-supabase run db import reset-password up test
