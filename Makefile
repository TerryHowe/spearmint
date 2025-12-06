.PHONY: build clean test run

BINARY_NAME=spearmint

build:
	go build -o $(BINARY_NAME) .

run: build
	./$(BINARY_NAME)

test:
	go test -v ./...

clean:
	go clean
	rm -f $(BINARY_NAME)
