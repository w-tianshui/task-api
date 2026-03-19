FROM golang:1.25 AS build
WORKDIR /app
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /task-api ./cmd/server

FROM gcr.io/distroless/base-debian12
COPY --from=build /task-api /task-api
EXPOSE 8080
ENTRYPOINT ["/task-api"]
