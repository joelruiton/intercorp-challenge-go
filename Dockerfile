# --- Etapa de build ---
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download 2>/dev/null || true
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /qr-api .

# --- Etapa final (imagen mínima) ---
FROM alpine:3.19
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=builder /qr-api .

EXPOSE 3000
ENV PORT=3000
ENV NODE_API_URL=http://node-api:3001
ENV JWT_SECRET=dev-secret-change-me
ENV DEMO_USERNAME=admin
ENV DEMO_PASSWORD=admin123

CMD ["./qr-api"]
