FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.25-alpine AS backend-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /taskflow ./cmd

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=backend-builder /taskflow ./taskflow
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist
COPY migrations ./migrations
ENV PORT=8080 \
    STATIC_DIR=/app/frontend/dist \
    AUTO_MIGRATE=true
USER app
EXPOSE 8080
CMD ["./taskflow"]
