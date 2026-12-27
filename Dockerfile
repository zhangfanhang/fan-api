FROM node:24-alpine AS ui
WORKDIR /ui
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go .
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /fan-api .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=backend /fan-api .
COPY --from=ui /ui/dist web/dist
COPY config.yaml .
USER 65532:65532
ENV LISTEN_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/app/fan-api"]
