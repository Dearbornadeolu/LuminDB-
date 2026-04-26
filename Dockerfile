# Stage 1: Build Frontend
FROM node:20-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm install
COPY frontend/ ./
RUN npm run build

# Stage 2: Build Backend
FROM golang:1.24-alpine AS backend-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 GOOS=linux go build -o lumindb ./cmd/lumindb

# Stage 3: Final Image
FROM alpine:3.18
WORKDIR /root/
COPY --from=backend-builder /app/lumindb .

# Default Environment Variables
ENV PORT=8080
ENV DATABASE_URL=""
ENV APP_PASSWORD=""
ENV READ_ONLY=true

EXPOSE 8080

CMD ["./lumindb"]
