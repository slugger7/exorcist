dtos:
	mkdir -p ./apps/server/ts
	go run ./apps/server/cmd/enum-export
	tygo generate
	rm -rf ./apps/web/src/dto
	mv ./apps/server/ts ./apps/web/src/dto

mocks:
	./apps/server/scripts/generate-mocks.sh

test:
	@go test ./apps/server/... -v

run:
	@go run ./apps/server/cmd/exorcist
