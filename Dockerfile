FROM golang:1.26.5-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/rellia ./cmd/rellia

FROM alpine:3.24
RUN apk add --no-cache ca-certificates && addgroup -S rellia && adduser -S -G rellia rellia
COPY --from=build /out/rellia /usr/local/bin/rellia
USER rellia
EXPOSE 10000
ENTRYPOINT ["/usr/local/bin/rellia"]
