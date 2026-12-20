package bootstrap

import (
	scannerapiserver "scanner-service/internal/api/scanner_api_server"
	"scanner-service/internal/producer"
)

func InitScannerAPI(scannerProducer *producer.Producer) *scannerapiserver.Server {
	return scannerapiserver.NewServer(scannerProducer)
}
