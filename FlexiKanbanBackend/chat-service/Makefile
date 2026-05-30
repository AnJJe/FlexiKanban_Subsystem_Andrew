PROTO_DIR := proto
PROTO_OUT := proto/gen
PROTO_SYS_INCLUDE := /usr/include
GOCACHE ?= $(CURDIR)/.gocache

PROTO_INCLUDES := -I $(PROTO_DIR)
ifneq ("$(wildcard $(PROTO_SYS_INCLUDE)/google/protobuf/empty.proto)","")
PROTO_INCLUDES += -I $(PROTO_SYS_INCLUDE)
endif
ifneq ("$(wildcard /usr/local/include/google/protobuf/empty.proto)","")
PROTO_INCLUDES += -I /usr/local/include
endif

.PHONY: all proto build run tidy lint docker

all: build

proto:
	@mkdir -p $(PROTO_OUT)
	protoc \
		$(PROTO_INCLUDES) \
		--go_out=$(PROTO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_OUT) --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/chat/v1/chat.proto $(PROTO_DIR)/chat/event/v1/chat_event.proto

build:
	GOCACHE=$(GOCACHE) go build ./...

run:
	GOCACHE=$(GOCACHE) go run ./cmd/chat-service

lint:
	GOCACHE=$(GOCACHE) go vet ./...

clean:
	rm -rf $(GOCACHE) $(PROTO_OUT)

tidy:
	GOCACHE=$(GOCACHE) go mod tidy

docker:
	docker build -t chat-service:latest .
