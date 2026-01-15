BINARY_NAME ?= replicamonitor

.PHONY: build
build:
	go build -o $(BINARY_NAME) .

.PHONY: test
test:
	go test ./...

.PHONY: run
run:
	go run . --config.my-cnf=.my.cnf

.PHONY: docker-build
docker-build:
	docker build -t replicamonitor:local .
