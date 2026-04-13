FROM node:22-alpine AS frontend-build
WORKDIR /frontend

COPY frontend/package.json frontend/tsconfig.json frontend/vite.config.ts frontend/index.html ./
COPY frontend/src ./src
COPY frontend/public ./public

RUN npm install
RUN npm run build

FROM golang:1.23-alpine AS backend-build
WORKDIR /app

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/. .
COPY --from=frontend-build /frontend/dist ./web

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/pharma-platform ./cmd/server

FROM alpine:3.20
WORKDIR /app

RUN adduser -D -u 10001 appuser

COPY --from=backend-build /bin/pharma-platform /usr/local/bin/pharma-platform
COPY --from=backend-build /app/web ./web
COPY --from=backend-build /app/migrations ./migrations

USER appuser

EXPOSE 8080

ENTRYPOINT ["pharma-platform"]
