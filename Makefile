.PHONY: test test-race fuzz tidy lint fmt fix

test:
	go test ./...

test-race:
	go test -race ./...

fuzz:
	go test -run=^$ -fuzz=FuzzInputParser -fuzztime=10s ./internal/terminal

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

fmt:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

fix:
	go fix ./...
