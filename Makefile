.PHONY: proto build test test-cover up down

proto:
	protoc -I proto --go_out=gen --go_opt=module=finapp/gen \
	    --go-grpc_out=gen --go-grpc_opt=module=finapp/gen \
	    proto/ledger/v1/ledger.proto

build:
	go build ./...

test:
	go test ./... -count=1

test-cover:
	go test ./... -count=1 -coverprofile=cover.out && go tool cover -func=cover.out

up:
	docker compose up --build -d

down:
	docker compose down -v