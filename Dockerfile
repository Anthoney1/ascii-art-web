FROM golang:1.21-alpine AS builder

LABEL stage="builder"
LABEL description="Build stage: compiles ascii-art-web Go binary"

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o ascii-art-web .


FROM alpine:3.19

LABEL maintainer="gamp"
LABEL version="1.0"
LABEL description="ASCII Art Web -- color, align, justify, reverse"
LABEL org.opencontainers.image.title="ascii-art-web"
LABEL org.opencontainers.image.description="ASCII art generator web app built in Go"
LABEL org.opencontainers.image.version="1.0.0"
LABEL org.opencontainers.image.authors="gamp"

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/ascii-art-web .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static    ./static

RUN chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

CMD ["/app/ascii-art-web"]
