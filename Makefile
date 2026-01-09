run:
	go run cmd/api/main.go

sqlc:
	sqlc generate

migrate-up:
	# Add your migration command here (e.g. migrate -path sql/schema -database "postgresql://..." up)
	@echo "Migrations not configured yet. Run manually using psql or migrate tool."

tidy:
	go mod tidy
	go mod vendor