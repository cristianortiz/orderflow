GO ?= go
ZIP ?= zip
TF_DIR := infra/envs/dev
DIST_DIR := $(TF_DIR)/dist
BOOTSTRAP := $(DIST_DIR)/bootstrap
LAMBDA_ZIP := $(DIST_DIR)/orders-api.zip
COVERAGE_FILE ?= coverage.out

.PHONY: test build package verify-package tf-fmt tf-validate tf-plan clean

test:
	$(GO) test -coverprofile="$(COVERAGE_FILE)" ./...
	$(GO) tool cover -func="$(COVERAGE_FILE)" | tail -n 1

build:
	mkdir -p "$(DIST_DIR)"
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 $(GO) build -trimpath -o "$(BOOTSTRAP)" ./cmd/orders-api

package: build
	cd "$(DIST_DIR)" && $(ZIP) -q -X orders-api.zip bootstrap

verify-package: package
	file "$(BOOTSTRAP)"
	unzip -l "$(LAMBDA_ZIP)"

tf-fmt:
	cd "$(TF_DIR)" && terraform fmt -check

tf-validate:
	cd "$(TF_DIR)" && AWS_PROFILE=orderflow terraform validate

tf-plan: verify-package tf-fmt tf-validate
	cd "$(TF_DIR)" && AWS_PROFILE=orderflow terraform plan

clean:
	rm -f "$(BOOTSTRAP)" "$(LAMBDA_ZIP)" "$(COVERAGE_FILE)"
