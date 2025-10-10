.PHONY: test build proto
.SILENT: test-coverage

all: config test

config:
	go mod download

test:
	go test -v ./...

coverage:
	echo "=== running tests ==="
	go test -coverprofile=.coverage.out -timeout 30s ./...
	echo "=== coverage report ==="
	go tool cover -func=.coverage.out

build:
	mkdir -p ./dist
	CGO_ENABLED=0 GOOS=linux GO_ARCH=amd64 go build -a -installsuffix cgo -o ./dist/worsectrl ./cmd/worsectrl/

install:
	go get -u ./...

env:
	docker compose up -d redis

env-stop:
	docker compose down

start:
	PCTRL_REDIS_ADDR=127.0.0.1:6379 PCTRL_REDIS_KEY_PREFIX=pctrl:local go run examples/basic/main.go 
