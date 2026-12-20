FROM node:22.24.0-bookworm-slim AS frontend
WORKDIR /src
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.24.13 AS backend
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /calendar ./cmd/server

FROM alpine:3.23
WORKDIR /app
RUN mkdir /data && chown 10001:10001 /data
COPY --from=backend /calendar ./calendar
COPY --from=frontend /src/dist ./dist
ENV STATIC_DIR=/app/dist DB_PATH=/data/calendar.db
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/app/calendar"]
