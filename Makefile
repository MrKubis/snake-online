up:
	docker compose -f deploy/compose.yaml up -d
down:
	docker compose -f deploy/compose.yaml down

run-%:
	go run ./cmd/$*
