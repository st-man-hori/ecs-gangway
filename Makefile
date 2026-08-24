BINARY := ecs-gangway

.PHONY: build test fmt install clean

build:
	go build -o bin/$(BINARY) ./cmd/ecs-gangway

test:
	go test ./...

fmt:
	gofmt -l .

install:
	go install ./cmd/ecs-gangway

clean:
	rm -rf bin
