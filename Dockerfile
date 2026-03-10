# Этап 1: Сборка
FROM golang:1.21-alpine AS builder
WORKDIR /app
# Копируем файлы зависимостей (если есть go.mod)
COPY go.mod ./
RUN go mod download
# Копируем весь код и собираем
COPY . .
RUN go build -o main .

# Этап 2: Запуск (делаем образ легким)
FROM alpine:latest
WORKDIR /root/
# Копируем только скомпилированный файл и папки со статикой/шаблонами
COPY --from=builder /app/main .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Открываем порт 8080
EXPOSE 8080
CMD ["./main"]