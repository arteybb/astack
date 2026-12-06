.PHONY: fmt lint arch build vet test vuln mod check-fast check tools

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

vuln:
	govulncheck ./...

mod:
	go mod verify
	go mod tidy -diff

check-fast: build vet lint arch

check: check-fast mod test vuln

tools:
	astack doctor
