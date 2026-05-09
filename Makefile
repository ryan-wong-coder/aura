.PHONY: api-test api-run web-install web-dev web-build web-test

api-test:
	cd apps/api && go test ./...

api-run:
	cd apps/api && go run ./cmd/aura serve

web-install:
	corepack pnpm install

web-dev:
	corepack pnpm --filter web dev

web-build:
	corepack pnpm --filter web build

web-test:
	corepack pnpm --filter web test
