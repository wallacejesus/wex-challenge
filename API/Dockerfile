FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/wex-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /bin/wex-api /wex-api
EXPOSE 8080
ENTRYPOINT ["/wex-api"]
