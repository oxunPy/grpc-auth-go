gen:
	@protoc \
	--proto_path=protos "protos/protobuf/sso.proto" \
	--go_out=protos/gen/sso --go_opt=paths=source_relative \
	--go-grpc_out=protos/gen/sso --go-grpc_opt=paths=source_relative
