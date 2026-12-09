.PHONY: all protos

all: protos

protos:
	cd .. && go install
	cp ../integration_tests/fetch.pb.ts .
	protoc -I . --grpc-gateway-ts_out=template=../integration_tests/gateway-ts.go.tpl:. \
		log.proto environment.proto datasource/datasource.proto
