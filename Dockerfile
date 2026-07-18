# Build
FROM golang:1.26-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /pods-reader .

# Runtime
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /pods-reader /pods-reader

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/pods-reader"]
