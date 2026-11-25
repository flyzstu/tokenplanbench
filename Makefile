.PHONY: build test test-integration vet fmt run-example run-mock

build:
	go build ./cmd/tpb

test:
	go test ./...

test-integration:
	go test ./cmd/tpb -run '^TestMockWorkflow$$' -count=1 -v

vet:
	go vet ./...

fmt:
	gofmt -w $$(find cmd internal -name '*.go' -type f)

run-example:
	go run ./cmd/tpb benchmark run --config configs/example.yaml --data datasets

run-mock:
	go run ./cmd/tpb benchmark run --config configs/mock.yaml --data datasets
