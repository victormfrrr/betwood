# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Instala dependências do sistema
RUN apk add --no-cache git ca-certificates

# Copia arquivos de módulo
COPY go.mod go.sum ./
RUN go mod download

# Copia código fonte
COPY . .

# Build da aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o betwood ./cmd/main.go

# Run stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

WORKDIR /root/

# Copia binário do builder
COPY --from=builder /app/betwood .

# Expõe a porta
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/api/v1/health || exit 1

# Executa a aplicação
CMD ["./betwood"]
