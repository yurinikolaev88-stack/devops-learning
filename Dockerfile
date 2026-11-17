# --- ЭТАП 1: Сборка бинарника ---
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Копируем зависимости
COPY go.mod go.sum* ./
RUN go mod download

# Копируем весь остальной код
COPY . .

# Собираем статический бинарник под Linux
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server

# --- ЭТАП 2: Финальный легкий образ ---
FROM alpine:latest

WORKDIR /root/

# Забираем из первого этапа готовый бинарник
COPY --from=builder /app/main .

# Указываем порт, который слушает твое приложение (замени на свой, если нужно, например 8080)
EXPOSE 8080

# Запуск бинарника
CMD ["./main"]
