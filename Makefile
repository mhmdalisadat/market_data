APP=market-data
GO?=go
IMAGE?=avent_price:local

.PHONY: fmt vet test run build docker-build docker-run tidy

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

tidy:
	$(GO) mod tidy

build:
	$(GO) build -o bin/$(APP) ./cmd/server

run:
	$(GO) run ./cmd/server

docker-build:
	docker build -t $(IMAGE) .

docker-run:
	docker run --rm -p 8080:8080 -e API_KEYS="$(API_KEYS)" $(IMAGE)
