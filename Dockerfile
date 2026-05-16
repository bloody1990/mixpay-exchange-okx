FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /exchange ./cmd/server

FROM alpine:3.19
COPY --from=build /exchange /exchange
EXPOSE 8080
ENTRYPOINT ["/exchange"]
