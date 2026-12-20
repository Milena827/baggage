.PHONY: generate-api
generate-api:
	"C:\Program Files\Git\bin\bash.exe" /x/scripts/generate.sh

.PHONY: up
up:
	docker compose -p airport-baggage up -d

.PHONY: down
down:
	docker compose -p airport-baggage down

.PHONY: cov
cov:
	cd baggage-service && go test -cover ./...
	cd scanner-service && go test -cover ./...

.PHONY: mock
mock:
	cd baggage-service && mockery
