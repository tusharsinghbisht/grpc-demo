# Minimal gRPC in Go

## Install

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is in your PATH.

## Generate code

```bash
protoc --go_out=. --go-grpc_out=. proto/hello.proto
```

This generates:

- proto/hello.pb.go
- proto/hello_grpc.pb.go

## Run

Terminal 1:

```bash
go run server/main.go
```

Terminal 2:

```bash
go run client/main.go
```

Expected output:

```
Hello Tushar
```
# grpc-demo
