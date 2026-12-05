BINARY      ?= alidade
IMG         ?= ghcr.io/blakeridgway/alidade-operator:dev
INGEST_IMG  ?= ghcr.io/blakeridgway/alidade-ingest:dev

.PHONY: all build test vet rust-check helm-lint install-crds build-images clean

all: build rust-check test helm-lint

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

rust-check:
	cd ingest && cargo check

helm-lint:
	helm lint charts/alidade

install-crds:
	kubectl apply -f config/crd/bases

build-images:
	docker build -f Dockerfile.operator -t $(IMG) .
	docker build -f Dockerfile.ingest -t $(INGEST_IMG) .

clean:
	rm -rf bin ingest/target
