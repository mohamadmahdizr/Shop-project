FROM golang:latest AS BUILDER

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /app/bin && \
    for cmd in cmd/*/; do \
        if [-d "$cmd"]; then \
            binary=$(basename $cmd); \
            echo "Building $binary..."; \
            CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/$binary ./$cmd; \
        fi \
    done




FROM  apline:latest

RUN apk --no-cach add ca-certificates

WORKDIR /root/

COPY --form=builder /app/bin/* ./


CMD["./api"]