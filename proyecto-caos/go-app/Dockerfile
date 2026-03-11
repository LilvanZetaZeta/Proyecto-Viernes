FROM golang:1.23-alpine
WORKDIR /app
COPY . .
# Forzamos la instalación de una versión de Gin compatible con Go 1.23
RUN go mod init app && \
    go get github.com/gin-gonic/gin@v1.10.0 && \
    go get github.com/lib/pq && \
    go mod tidy && \
    go build -o main .
CMD ["./main"]