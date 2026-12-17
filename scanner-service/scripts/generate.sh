#!/bin/bash

protoc -I api/ \
  --go_out=internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=internal/pb --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=internal/pb --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out=internal/pb/swagger --openapiv2_opt=logtostderr=true \
  api/scanner_api/scanner.proto

echo "Protobuf files generated successfully!"