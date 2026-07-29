NAME = mdcii
BIN_DIR ?= ./bin
VERSION ?= $(shell git describe --match=NeVeRmAtCh --always --abbrev=40 --dirty)
GO_LDFLAGS = -tags 'netgo osusergo static_build'
GO_ARCH = amd64

all: proto-cod mdcii

bshdump: test
	GOOS=linux GOARCH=${GO_ARCH} go build -o ${BIN_DIR}/bshdump cmd/bshdump/main.go

proto-cod:
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.32.0
	@mkdir -p tools/protoc
	curl -L https://github.com/protocolbuffers/protobuf/releases/download/v34.1/protoc-34.1-linux-x86_64.zip -o tools/protoc.zip
	@unzip -o tools/protoc.zip -d tools/protoc/
	tools/protoc/bin/protoc --proto_path=proto --go_out=. --go_opt=module=github.com/siredmar/mdcii-engine proto/anno1602/cod.proto

test:
	go test ./...

.PHONY: bin
bin:
	mkdir -p ${BIN_DIR}

.PHONY: assets_generator
assets_generator: bin
	go build -o ${BIN_DIR}/assets_generator cmd/assets_generator/main.go

.PHONY: mdcii
mdcii: bin
	go build -tags 'raylib rgfw allrenderers' -o ${BIN_DIR}/mdcii ./cmd/mdcii

.PHONY: check test clean
