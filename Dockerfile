# Многоступенчатая сборка
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Копируем файлы зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN go build -o alpha-strike .

# Финальный образ
FROM alpine:latest

# Устанавливаем зависимость для зон
RUN apk --no-cache add tzdata

WORKDIR /root/

# Копируем бинарник и статические файлы
COPY --from=builder /app/alpha-strike .
COPY --from=builder /app/static ./static
COPY --from=builder /app/data ./data

# Создаем папки для данных
RUN mkdir -p /root/data

# Открываем порт
EXPOSE 8121

# Запускаем приложение
CMD ["./alpha-strike"]