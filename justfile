VERSION := `git describe --tags`
TAG := "latest"

build:
    go build -o bin/laelia -ldflags="-X main.version={{ VERSION }}"

docker-build:
    docker build . --tag laelia:local

example:
    go run main.go example -o .build

example-docker:
    docker run --rm -v ./example:/example ghcr.io/iljarotar/laelia:{{ TAG }} example -o .build
