all:
	go fmt ./...
	go build "./cmd/indexpage"
	go build "./cmd/stamp"
	go build "./cmd/wifky2md"
	go build "./cmd/wifky2fs"

install:
	go install "./cmd/indexpage"
	go install "./cmd/stamp"
	go install "./cmd/wifky2md"
	go install "./cmd/wifky2fs"
