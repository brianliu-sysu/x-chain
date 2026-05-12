build:
	go build -o x-chain ./cmd/main.go

run: build
	./x-chain

test:
	go test ./...

clean:
	rm -f x-chain
