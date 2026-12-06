# Stage 1: Build React Frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build Go Backend
FROM golang:alpine AS backend-builder
ENV GOTOOLCHAIN=auto
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /cbt-server ./cmd/server \
 && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /cbt-seed ./cmd/seed \
 && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /cbt-loadseed ./cmd/loadseed

# Stage 3: Minimal Alpine Runtime (~35MB)
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=backend-builder /cbt-server /app/cbt-server
COPY --from=backend-builder /cbt-seed /app/cbt-seed
COPY --from=backend-builder /cbt-loadseed /app/cbt-loadseed
COPY --from=backend-builder /app/backend/storage/templates /app/storage/templates
COPY --from=frontend-builder /app/frontend/dist /app/frontend_dist

ENV APP_PORT=8080 \
    APP_TIMEZONE=Asia/Jakarta \
    STORAGE_PATH=/app/storage \
    FRONTEND_DIST_PATH=/app/frontend_dist

EXPOSE 8080
CMD ["/app/cbt-server"]
