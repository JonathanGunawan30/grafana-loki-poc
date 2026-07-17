FROM golang:1.26-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/server ./cmd

FROM alpine:3.22
COPY --from=build /app/server /server
CMD ["/server"]
