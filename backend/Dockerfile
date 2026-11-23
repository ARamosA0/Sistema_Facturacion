# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS base
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && chown -R 1000:1000 /go
ENV GOCACHE=/tmp/go-cache GOFLAGS=-buildvcs=false

# Development: source is bind-mounted; restart the container to pick up changes.
FROM base AS dev
USER 1000:1000
CMD ["go", "run", "./cmd/api"]

FROM base AS build
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/ /app/
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/api"]
