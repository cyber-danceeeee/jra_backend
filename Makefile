SHELL := /bin/bash

PROJECT_NAME := "jra"
PKG := "$(PROJECT_NAME)"
PKG_LIST := $(shell go list ${PKG}/... | grep -v /vendor/ | grep -v /api/ | grep -v /cmd/)



.PHONY: ci-lint
# Check the code specification against the rules in the .golangci.yml file
ci-lint:
	@gofmt -s -w .
	golangci-lint run ./...


.PHONY: test
# Test *_test.go files, the parameter -count=1 means that caching is disabled
test:
	go test -count=1 -short ${PKG_LIST}


.PHONY: cover
# Generate test coverage
cover:
	go test -short -coverprofile=cover.out -covermode=atomic ${PKG_LIST}
	go tool cover -html=cover.out


.PHONY: graph
# Generate interactive visual function dependency graphs
graph:
	@echo "generating graph ......"
	@cp -f cmd/jra/main.go .
	go-callvis -skipbrowser -format=svg -nostd -file=jra jra
	@rm -f main.go jra.gv


.PHONY: docs
# Generate swagger docs, only for ⓵ Create web server based on sql
docs:
	@bash scripts/swag-docs.sh


.PHONY: build
# Build a Linux binary for the current machine architecture (override with GOARCH if needed)
build:
	@echo "building 'jra', linux binary file will output to 'cmd/jra'"
	@cd cmd/jra && CGO_ENABLED=0 GOOS=linux GOARCH=$${GOARCH:-$$(go env GOARCH)} go build


.PHONY: run
# Build and run service, you can specify the configuration file, e.g. make run Config=configs/dev.yml
run:
	@bash scripts/run.sh $(Config)

.PHONY: demo-user
demo-user:
	@bash scripts/create-demo-user.sh

.PHONY: migrate-admin
migrate-admin:
	@set -a; test ! -f .env.local || . ./.env.local; set +a; go run ./cmd/migrate-admin

.PHONY: create-admin
create-admin:
	@set -a; test ! -f .env.local || . ./.env.local; set +a; go run ./cmd/create-admin

.PHONY: wallet-adjust
wallet-adjust:
	@bash scripts/wallet-adjust.sh $(DIRECTION) $(AMOUNT)


.PHONY: run-nohup
# Run service with nohup in local, you can specify the configuration file, e.g. make run-nohup Config=configs/dev.yml, if you want to stop the server, pass the parameter stop, e.g. make run-nohup CMD=stop
run-nohup:
	@bash scripts/run-nohup.sh $(Config) $(CMD)


.PHONY: run-docker
# Build the backend image, start MySQL 8, import scripts/jra.sql on first startup, and run the backend
run-docker:
	@test -s scripts/jra.sql || { echo "Missing scripts/jra.sql; copy it to this server before running make run-docker" >&2; exit 1; }
	@$(MAKE) image-build-local
	@bash scripts/deploy-docker.sh

.PHONY: docker-credentials
# Show the generated MySQL login details for the Docker deployment
docker-credentials:
	@bash scripts/docker-credentials.sh


.PHONY: binary-package
# Packaged binary files
binary-package: build
	@bash scripts/binary-package.sh


.PHONY: deploy-binary
# Deploy binary to remote linux server, e.g. make deploy-binary USER=root PWD=123456 IP=192.168.1.10
deploy-binary: binary-package
	@expect scripts/deploy-binary.sh $(USER) $(PWD) $(IP)


.PHONY: image-build-local
# Build image for local docker, tag=latest, use binary files to build
image-build-local: build
	@bash scripts/image-build-local.sh


.PHONY: image-build
# Build image for remote repositories, use binary files to build, e.g. make image-build REPO_HOST=addr TAG=latest
image-build:
	@if [ -z "$(REPO_HOST)" ]; then \
		echo "ERROR: REPO_HOST is required. Usage: make image-build REPO_HOST=xxx"; \
		exit 1; \
	fi
	@bash scripts/image-build.sh $(REPO_HOST) $(TAG)


.PHONY: image-build2
# Build image for remote repositories, phase II build, e.g. make image-build2 REPO_HOST=addr TAG=latest
image-build2:
	@if [ -z "$(REPO_HOST)" ]; then \
		echo "ERROR: REPO_HOST is required. Usage: make image-build2 REPO_HOST=xxx"; \
		exit 1; \
	fi
	@bash scripts/image-build2.sh $(REPO_HOST) $(TAG)


.PHONY: image-push
# Push docker image to remote repositories, e.g. make image-push REPO_HOST=addr TAG=latest
image-push:
	@if [ -z "$(REPO_HOST)" ]; then \
		echo "ERROR: REPO_HOST is required. Usage: make image-push REPO_HOST=xxx TAG=latest"; \
		exit 1; \
	fi
	@bash scripts/image-push.sh $(REPO_HOST) $(TAG)


.PHONY: deploy-k8s
# Deploy service to k8s
deploy-k8s:
	@bash scripts/deploy-k8s.sh


.PHONY: update-config
# Update internal/config code base on yaml file
update-config:
	@sponge config --server-dir=.


.PHONY: clean
# Clean binary file, cover.out, template file
clean:
	@rm -vrf cmd/jra/jra*
	@rm -vrf cover.out
	@rm -vrf main.go jra.gv
	@rm -vrf internal/ecode/*.go.gen*
	@rm -vrf internal/routers/*.go.gen*
	@rm -vrf internal/handler/*.go.gen*
	@rm -vrf internal/service/*.go.gen*
	@rm -rf jra-binary.tar.gz
	@echo "clean finished"


# Show help
help:
	@echo ''
	@echo 'Usage:'
	@echo '  make <target>'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")-1); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[1;36m  %-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := all
