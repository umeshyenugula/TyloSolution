# Stage 1: Build React + Vite Frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
ARG VITE_API_BASE_URL=/api/v1
ARG VITE_RAZORPAY_KEY_ID=
ENV VITE_API_BASE_URL=${VITE_API_BASE_URL}
ENV VITE_RAZORPAY_KEY_ID=${VITE_RAZORPAY_KEY_ID}
RUN npm run build

# Stage 2: Build Go Backend API & Admin CLI
FROM golang:1.26-alpine AS backend-builder
WORKDIR /app/backend
RUN apk add --no-cache ca-certificates git
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/tylosolution-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/tylosolution ./cmd/admin

# Stage 3: Unified Production Runtime (Frontend SPA + Go REST API)
FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata wget
COPY --from=backend-builder /out/tylosolution-api /usr/local/bin/tylosolution-api
COPY --from=backend-builder /out/tylosolution /usr/local/bin/tylosolution
COPY --from=frontend-builder /app/frontend/dist /app/frontend_dist
RUN mkdir -p /app/storage_data

ENV PORT=8080
ENV FRONTEND_DIST_DIR=/app/frontend_dist
ENV STORAGE_LOCAL_ROOT=/app/storage_data

EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

CMD ["tylosolution-api"]
