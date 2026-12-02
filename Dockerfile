FROM golang:1.26.5-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/fathom ./cmd/fathom

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && addgroup -S fathom && adduser -S -G fathom fathom
COPY --from=build /out/fathom /usr/local/bin/fathom
USER fathom
EXPOSE 10000
ENTRYPOINT ["/usr/local/bin/fathom"]
