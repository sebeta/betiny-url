FROM golang:1.27-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o betiny-url .

FROM alpine:3.20

WORKDIR /app

COPY --from=build /app/betiny-url .

EXPOSE 8080

CMD ["./betiny-url"]
