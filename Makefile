
.PHONY: server run build test clean

server:
	set APP_ENV=dev&& nodemon --watch . --ext go --exec "go run main.go"

run:
	go run main.go

build:
	go build -o bin/server.exe main.go

test:
	go test ./...

clean:
	if exist bin rmdir /s /q bin
