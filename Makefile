.PHONY: docs
docs:
	swag init \
	--dir ./cmd/server,./internal/transport/http,./pkg/api \
	--parseInternal \
	-o ./pkg/docs


.PHONY: server
server:
	go run ./cmd/server


.PHONY: setup
setup:
	go run ./cmd/setup


.PHONY: dev
dev:
	docker compose up -d
	go run ./cmd/setup
	go run ./cmd/server
