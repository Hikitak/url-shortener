# Этап сборки
FROM golang:1.19-alpine AS builder

# Установка зависимостей для сборки
RUN apk add --no-cache git

# Создание рабочей директории
WORKDIR /app

# Копирование модулей и загрузка зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копирование исходного кода
COPY . .

# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -o url-shortener .

# Финальный этап
FROM alpine:3.16

# Установка зависимостей для runtime
RUN apk add --no-cache ca-certificates

# Создание пользователя app
RUN adduser -D -g '' app

# Переключение на пользователя app
USER app

# Копирование бинарника из этапа сборки
COPY --from=builder /app/url-shortener /app/

# Рабочая директория
WORKDIR /app

# Экспоз порта
EXPOSE 8080

# Команда запуска
CMD ["./url-shortener"]