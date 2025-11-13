# Build stage
FROM golang:alpine3.22 AS builder

WORKDIR /build

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64
RUN go build -ldflags="-s -w" -o praisindo-wms-e-customerandprofile-service .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder ["/build/praisindo-wms-e-customerandprofile-service", "build/.env", "/"]

COPY --from=builder ["/build/praisindo-wms-e-customerandprofile-service", "/"]

EXPOSE 3002

ENTRYPOINT ["/praisindo-wms-e-customerandprofile-service"]
