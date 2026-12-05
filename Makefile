BINARY      ?= alidade
IMG         ?= ghcr.io/blakeridgway/alidade-operator:dev
INGEST_IMG  ?= ghcr.io/blakeridgway/alidade-ingest:dev

.PHONY: all check build test vet fmt fmt-check lint rust-check rust-test helm-lint labels install-crds build-images clean

all: check

check: fmt-check lint build test rust-test helm-lint

build:
	go build ./...

test:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -w .
	cd ingest && cargo fmt

fmt-check:
	test -z "$$(gofmt -l .)"
	cd ingest && cargo fmt --check

lint:
	go vet ./...
	cd ingest && cargo clippy --all-targets -- -D warnings

rust-check:
	cd ingest && cargo check

rust-test:
	cd ingest && cargo test

helm-lint:
	helm lint charts/alidade

labels:
	./scripts/create-labels.sh

install-crds:
	kubectl apply -f config/crd/bases

build-images:
	docker build -f Dockerfile.operator -t $(IMG) .
	docker build -f Dockerfile.ingest -t $(INGEST_IMG) .

clean:
	rm -rf bin ingest/target
