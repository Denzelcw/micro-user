# Use the much smaller Alpine image
FROM golang:1.27-alpine

# Add protobuf-dev to get the standard .proto files (like timestamp.proto)
RUN apk add --no-cache protobuf protobuf-dev git curl

# Downloading googleapis
RUN git clone --depth=1 https://github.com/googleapis/googleapis /usr/local/include/googleapis

# Installing gRPC plugins for protoc
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

ENV PATH="$PATH:/go/bin"
WORKDIR /app