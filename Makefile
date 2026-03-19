run-lesson-1:
	go run ./lessons/01-hello-http

run-lesson-2:
	go run ./lessons/02-routes

run-lesson-3:
	go run ./lessons/03-json-api

run-lesson-4:
	go run ./lessons/04-task-api-singlefile

run-final:
	go run ./cmd/server

build:
	go build ./cmd/server

test:
	go test ./...
