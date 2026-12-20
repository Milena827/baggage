#!/bin/bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

API_DIR="$ROOT_DIR/api"
BAGGAGE_PB="$ROOT_DIR/baggage-service/internal/pb"
SCANNER_PB="$ROOT_DIR/scanner-service/internal/pb"

echo "Generating Baggage Service protobuf files..."

mkdir -p "$BAGGAGE_PB/baggage_api"
mkdir -p "$BAGGAGE_PB/models"
mkdir -p "$BAGGAGE_PB/swagger/baggage_api"

protoc -I "$API_DIR" \
  --go_out="$BAGGAGE_PB" \
  --go_opt=paths=source_relative \
  "$API_DIR/models/baggage_model.proto"

protoc -I "$API_DIR" \
  --go_out="$BAGGAGE_PB" \
  --go_opt=paths=source_relative \
  --go-grpc_out="$BAGGAGE_PB" \
  --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out="$BAGGAGE_PB" \
  --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out="$BAGGAGE_PB/swagger" \
  --openapiv2_opt=logtostderr=true \
  "$API_DIR/baggage_api/baggage.proto"

echo "Baggage Service generated successfully!"

echo "Generating Scanner Service protobuf files..."

mkdir -p "$SCANNER_PB/scanner_api"
mkdir -p "$SCANNER_PB/models"
mkdir -p "$SCANNER_PB/swagger/scanner_api"

protoc -I "$API_DIR" \
  --go_out="$SCANNER_PB" \
  --go_opt=paths=source_relative \
  "$API_DIR/models/scan_event.proto"

protoc -I "$API_DIR" \
  --go_out="$SCANNER_PB" \
  --go_opt=paths=source_relative \
  --go-grpc_out="$SCANNER_PB" \
  --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out="$SCANNER_PB" \
  --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out="$SCANNER_PB/swagger" \
  --openapiv2_opt=logtostderr=true \
  "$API_DIR/scanner_api/scanner.proto"

echo "Scanner Service generated successfully!"
echo "All protobuf files generated successfully!"
