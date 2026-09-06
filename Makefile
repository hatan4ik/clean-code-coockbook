PYTHON_CATALOG := python/services/catalog
PYTHON_CLEAN := clean_python
GO_CATALOG := go/services/catalog
GO_CLEAN := go_track/clean_go_system
GO_EDGE := go/services/edge
GO_BIN := $(shell go env GOPATH)/bin

.PHONY: all check proto proto.tools \
	py.catalog.lint py.catalog.type py.catalog.test py.clean.lint py.clean.type py.clean.test \
	go.catalog.fmt go.catalog.test go.clean.fmt go.clean.test go.edge.fmt go.edge.test

all: check

check: py.catalog.lint py.catalog.type py.catalog.test py.clean.lint py.clean.type py.clean.test go.catalog.fmt go.catalog.test go.clean.fmt go.clean.test go.edge.fmt go.edge.test

proto.tools: ## Install pinned, compatible protobuf generators.
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.31.0
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

proto: ## Generate Go and Python code from proto files
	PATH="$(GO_BIN):$$PATH" protoc -I proto \
		--go_out=$(GO_EDGE) --go_opt=module=clean-code-cookbook/go/services/edge \
		--go-grpc_out=$(GO_EDGE) --go-grpc_opt=module=clean-code-cookbook/go/services/edge \
		proto/user_bridge.proto
	python -m grpc_tools.protoc -I proto \
		--python_out=clean_python/src \
		--pyi_out=clean_python/src \
		--grpc_python_out=clean_python/src \
		proto/user_bridge.proto

py.catalog.lint:
	ruff check $(PYTHON_CATALOG)
	ruff format --check $(PYTHON_CATALOG)

py.catalog.type:
	mypy --strict $(PYTHON_CATALOG)

py.catalog.test:
	pytest $(PYTHON_CATALOG)/tests -q

py.clean.lint:
	cd $(PYTHON_CLEAN) && ruff check src tests
	cd $(PYTHON_CLEAN) && ruff format --check src tests

py.clean.type:
	cd $(PYTHON_CLEAN) && mypy --strict src

py.clean.test:
	cd $(PYTHON_CLEAN) && pytest tests -q

go.catalog.fmt:
	cd $(GO_CATALOG) && test -z "$$(gofmt -l .)"

go.catalog.test:
	cd $(GO_CATALOG) && go test -race ./...

go.clean.fmt:
	cd $(GO_CLEAN) && test -z "$$(gofmt -l .)"

go.clean.test:
	cd $(GO_CLEAN) && go test -race ./...

go.edge.fmt:
	cd $(GO_EDGE) && test -z "$$(gofmt -l .)"

go.edge.test:
	cd $(GO_EDGE) && go test -race ./...
