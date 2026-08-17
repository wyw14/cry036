.PHONY: test race vet run web-build
test:
	go test ./...
race:
	go test -race ./...
vet:
	go vet ./...
run:
	go run ./cmd/server
web-build:
	cd web && npm ci && npm run build
