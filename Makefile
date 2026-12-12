all:
	go fmt ./...
	go build "./cmd/wifky2md"
	go build "./cmd/wifky2fs"

install:
	go install "./cmd/wifky2fs"
