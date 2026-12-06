.PHONY: fmt lint arch build vet test test-integration vuln mod check-fast check tools run up down

fmt:
	golangci-lint fmt

lint:
	golangci-lint run

arch:
	astack check

build:
	go build ./...

vet:
	go vet ./...

test:
	go test -race -shuffle=on ./...

test-integration:
	go test -race -count=1 -tags=integration ./...

vuln:
	govulncheck ./...

mod:
	go mod verify
	go mod tidy -diff

check-fast: build vet lint arch

check: check-fast mod test vuln

tools:
	astack doctor

run:
	go run ./cmd/...

up:
	docker compose up -d --wait

down:
	docker compose down
