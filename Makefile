TEST?=$$(go list ./... | grep -v 'vendor')
HOSTNAME=octopus.com
NAMESPACE=com
NAME=octopusdeploy
BINARY=terraform-provider-${NAME}
VERSION=1.2.100

ifeq ($(OS), Windows_NT)
	OS_ARCH?=windows_386
	PROFILE=${APPDATA}/terraform.d
	EXT=.exe
else
 	PROFILE=~/.terraform.d
	UNAME_S := $(shell uname -s)
	ifeq ($(UNAME_S), Linux)
		OS_ARCH?=linux_amd64
	else
		UNAME_P := $(shell uname -p)
		ifeq ($(UNAME_P), arm)
			OS_ARCH?=darwin_arm64
		else
			OS_ARCH?=darwin_amd64
		endif
	endif
endif

.PHONY: default
default: install

.PHONY: build
build:
	go build -o ${BINARY}${EXT}

.PHONY: docs
docs:
	go generate main.go

.PHONY: release
release:
	GOOS=darwin GOARCH=amd64 go build -o ./bin/${BINARY}_${VERSION}_darwin_amd64
	GOOS=darwin GOARCH=arm64 go build -o ./bin/${BINARY}_${VERSION}_darwin_arm64
	GOOS=freebsd GOARCH=386 go build -o ./bin/${BINARY}_${VERSION}_freebsd_386
	GOOS=freebsd GOARCH=amd64 go build -o ./bin/${BINARY}_${VERSION}_freebsd_amd64
	GOOS=freebsd GOARCH=arm go build -o ./bin/${BINARY}_${VERSION}_freebsd_arm
	GOOS=linux GOARCH=386 go build -o ./bin/${BINARY}_${VERSION}_linux_386
	GOOS=linux GOARCH=amd64 go build -o ./bin/${BINARY}_${VERSION}_linux_amd64
	GOOS=linux GOARCH=arm go build -o ./bin/${BINARY}_${VERSION}_linux_arm
	GOOS=openbsd GOARCH=386 go build -o ./bin/${BINARY}_${VERSION}_openbsd_386
	GOOS=openbsd GOARCH=amd64 go build -o ./bin/${BINARY}_${VERSION}_openbsd_amd64
	GOOS=solaris GOARCH=amd64 go build -o ./bin/${BINARY}_${VERSION}_solaris_amd64
	GOOS=windows GOARCH=386 go build -o ./bin/${BINARY}_${VERSION}_windows_386
	GOOS=windows GOARCH=amd64 go build -o ./bin/${BINARY}_${VERSION}_windows_amd64

.PHONY: install
install: build
	mkdir -p $(PROFILE)/plugins/${HOSTNAME}/${NAMESPACE}/${NAME}/${VERSION}/${OS_ARCH}
	mv ${BINARY}${EXT} $(PROFILE)/plugins/${HOSTNAME}/${NAMESPACE}/${NAME}/${VERSION}/${OS_ARCH}

# Unit tests. Acceptance tests skip themselves when no Octopus instance is configured.
.PHONY: test
test:
	go test ./... $(TESTARGS) -timeout=10m

# Acceptance tests against the long-lived local Octopus started by `make testacc-up`.
# Select tests with TESTS, for example: make testacc TESTS='^TestAccOctopusDeployEnvironmentBasic$$'
TESTACC_COMPOSE=docker compose -f scripts/testacc/docker-compose.yml
OCTOTESTPORT?=18080
TESTS?=.

.PHONY: testacc
testacc:
	TF_ACC=1 TF_ACC_LOCAL=1 OCTOPUS_URL=http://localhost:$(OCTOTESTPORT) OCTOPUS_APIKEY=API-ABCDEFGHIJKLMNOPQURTUVWXYZ12345 \
		go test ./... -v -run '$(TESTS)' $(TESTARGS) -timeout 120m

.PHONY: testacc-up
testacc-up:
	@test -n "$$LICENSE" || { echo "Set LICENSE to a base64 encoded Octopus license" >&2; exit 1; }
	OCTOTESTPORT=$(OCTOTESTPORT) OCTOTESTMASTERKEY=$$(openssl rand -base64 32) $(TESTACC_COMPOSE) up -d
	OCTOTESTPORT=$(OCTOTESTPORT) scripts/testacc/wait-for-octopus.sh
	scripts/testacc/setup-gitea.sh

.PHONY: testacc-down
testacc-down:
	$(TESTACC_COMPOSE) down -v
# Provider gap report against the local Octopus started by `make testacc-up` (see tools/schemagap/README.md).
.PHONY: schema-gaps
schema-gaps:
	OCTOPUS_APIKEY=API-ABCDEFGHIJKLMNOPQURTUVWXYZ12345 \
		go run ./tools/schemagap -swagger http://localhost:$(OCTOTESTPORT)/api/swagger.json
