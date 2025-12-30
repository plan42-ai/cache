fmt:
	@gofmt -w .

lint:
	@go vet ./...

build:
	@go build ./...

test:
	@go test ./...
