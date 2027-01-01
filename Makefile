#
# This file is part of the Valkyrja Framework package.
#
# Copyright (c) 2016-present Melech Mizrachi
#
# Released under the MIT License. See LICENSE.md for details.
#

# Root task runner for this repository — the analog of PHP's
# composer.json, TypeScript's package.json, and Java's Gradle scripts. Drive
# every CI tool through these targets; check here first for exact target names.
#
# golangci-lint is pinned in .github/ci/lint/go.mod (an isolated tool module) and
# run via `go tool` so its version never mixes with the framework's own deps.
GOLANGCI_LINT ?= go tool -modfile=.github/ci/lint/go.mod golangci-lint

# valkyrjalint ships the golangci-lint configuration and the copyright header
# tool that every Valkyrja Go repository runs. It is pinned in the same isolated
# tool module as golangci-lint. See github.com/valkyrjaio/ci-golangcilint-go.
VALKYRJALINT ?= go tool -modfile=.github/ci/lint/go.mod valkyrjalint

# Gremlins is pinned in a tool module of its own, for the same reason. It can need
# a newer Go than the framework, and `go tool -modfile` never switches to the
# version that the tool module names, so this line does. `+auto` keeps the switch
# to the version of the framework where that one is newer. Gremlins runs the tests
# of the framework under the same version.
GREMLINS_GO := $(shell sed -n 's/^go //p' .github/ci/gremlins/go.mod)
GREMLINS ?= GOTOOLCHAIN=go$(GREMLINS_GO)+auto go tool -modfile=.github/ci/gremlins/go.mod gremlins

# Where `mutation` writes its report.
MUTATION_REPORT ?= mutation.out

# The package identifier this repository's headers name. It is read from the
# copyright header config, which is the one file that records it.
#
# Warning: never write the value here. `_create-repo.yml` rewrites the config and
# the header of every source file when it scaffolds a repository, and it does not
# read this file. A value written here therefore keeps saying `Project Template`
# in a repository that is not the template, and `make header-fix` then rewrites
# every correct header to the wrong package.
#
# `:=` rather than `?=`: the value is read once, at parse time. A recursive
# assignment re-runs `sed` at every reference.
#
# `$(shell ...)` reports no error of its own, so a changed quoting style or a
# moved config file yields an empty value. `require-package-identifier` below
# catches that. Warning: keep the check in a target, never in a top-level
# `ifeq`. Make reads a top-level conditional before it chooses a target, so a
# broken config would end every target, including `make help` and `make test`,
# which never read the identifier.
PACKAGE_IDENTIFIER := $(shell sed -n "s/^IDENTIFIER='\\(.*\\)'$$/\\1/p" .github/ci/copyright-header/config 2>/dev/null)

# The coverage floor, as a percentage. 100 is the definition of done; it is a hard
# floor, never lowered to accommodate a gap (cover the code, or leave it out of the
# build). Override only for a local spot check: `make coverage COVERAGE_FLOOR=90`.
COVERAGE_FLOOR ?= 100

# The path fragment that marks a package as test support, and drops it from the
# framework profile.
#
# Go attributes coverage to the package under test. A fixture that every
# component test exercises therefore reports 0% in a run of the whole module,
# because no test runs inside the fixture's own package. Dropping those packages
# is what keeps the framework profile a statement about the framework's own code,
# rather than a figure that an artifact of the tool decides.
#
# Every fixture still runs under `test` and under `coverage` alike. The harness
# below is the one whose own coverage is measured, and a fixture this pattern
# drops carries no logic of its own to measure.
COVERAGE_EXCLUDE ?= /fixtures/

# The test vector harness carries logic of its own — it compares a result, walks
# an error chain, copies a fixture and reads a checkout — so it answers for its
# own coverage, and `COVERAGE_EXCLUDE` above drops it from the framework profile.
#
# It takes a profile of its own because it needs `-coverpkg`. Its callers are the
# component tests, so a run of the whole module attributes its statements to no
# test at all. `-coverpkg` attributes them to every test that reaches them, which
# is what measures the harness honestly.
#
# The framework keeps the profile it has, measured without `-coverpkg`, so that
# one package's test cannot cover a framework function for another package and
# hide that the function has no test of its own. Each profile carries one floor,
# and `coverage` fails when either floor fails.
COVERAGE_HARNESS_PACKAGES ?= ./vector/fixtures/...
COVERAGE_HARNESS_PROFILE ?= coverage-harness.out
COVERAGE_HARNESS_FLOOR ?= 100

# The floor check for one profile: $(1) is the profile, $(2) the floor, $(3) what
# the profile measures.
#
# `go tool cover` only reports and always exits 0, so without this the profile was
# generated and then ignored — a run at 55% passed exactly like one at 100%.
#
# Statement coverage only: Go has no native branch coverage, so an untested branch
# inside a covered statement stays invisible here and is a review concern (see
# architecture/language/go/AGENTS.md).
#
# A profile whose packages hold no statement prints the same "total: (statements)
# 0.0%" as one that covers nothing, so the row count tells them apart, and no row fails.
define check_coverage_floor
@go tool cover -func=$(1) | awk -v floor='$(2)' -v subject='$(3)' ' \
	/^total:/ { total = $$3; next } \
	{ rows++ } \
	END { \
		if (rows == 0) { printf "FAIL  the profile for %s holds no row, so the floor measured nothing\n", subject; exit 1 } \
		sub(/%$$/, "", total); \
		if (total + 0 < floor + 0) { \
			printf "FAIL  %s statement coverage %.1f%% < %.1f%%\n", subject, total, floor; exit 1 \
		} \
		printf "PASS  %s statement coverage %.1f%% >= %.1f%%\n", subject, total, floor \
	}'
endef

.DEFAULT_GOAL := ci

.PHONY: ci
ci: tidy-check config-check header-check fmt-check lint coverage ## Run the full CI gate

.PHONY: config-write
config-write: ## Write .golangci.yml from the shared configuration
	$(VALKYRJALINT) config > .golangci.yml

# `diff` rather than a flag on the command: it matches `go mod tidy -diff`, and it
# prints what differs instead of only reporting that something does.
#
# Warning: never pipe the generator straight into `diff`. `make` runs a recipe under
# `/bin/sh`, which has no `pipefail`, so the pipeline reports `diff`'s status. A
# generator that fails writes nothing, `diff` then reports the whole file as removed,
# and the recipe blames a stale file for a crash. Write the output to a file first, so
# the generator's own status ends the recipe and its stderr is what the reader sees.
.PHONY: config-check
config-check: ## Fail where .golangci.yml differs from the shared configuration
	@generated=$$(mktemp); trap 'rm -f "$$generated"' EXIT; \
		$(VALKYRJALINT) config > "$$generated" \
		&& { diff -u .golangci.yml "$$generated" \
			|| { echo 'FAIL  .golangci.yml is stale. Run: make config-write'; exit 1; }; }

.PHONY: require-package-identifier
require-package-identifier:
	@test -n '$(PACKAGE_IDENTIFIER)' || { \
		printf 'Could not read IDENTIFIER from %s\n' .github/ci/copyright-header/config >&2; \
		exit 1; \
	}

.PHONY: header-fix
header-fix: require-package-identifier ## Write the copyright header into every Go file that lacks it
	$(VALKYRJALINT) header -package '$(PACKAGE_IDENTIFIER)' -w .

.PHONY: header-check
header-check: require-package-identifier ## Fail where a Go file carries no copyright header, or the wrong one
	@$(VALKYRJALINT) header -package '$(PACKAGE_IDENTIFIER)' . \
		&& echo 'PASS  every Go file carries the copyright header' \
		|| { echo 'FAIL  the files above need the header. Run: make header-fix'; exit 1; }

.PHONY: build
build: ## Compile every package
	go build ./...

.PHONY: test
test: ## Run tests with the race detector
	go test -race ./...

.PHONY: coverage
coverage: ## Run tests with coverage and fail below COVERAGE_FLOOR
# `-count=1` because a cached result replays the profile that produced it, and
# that profile carries the line numbers of the source it was built from. A run
# that mixes cached profiles with fresh ones therefore merges blocks that
# describe different source, and reports a figure that belongs to neither.
#
# The floor then fails, or passes, for a reason that is not the code, and passing
# is the dangerous direction: `go test` keys its cache on each package's own test
# sources, so deleting a test rebuilds that package alone, and every other test
# binary replays a profile that still marks the deleted test's statements as
# covered. The floor would pass over code whose test is gone, which is the one
# thing it exists to catch.
	go test -count=1 -race -covermode=atomic -coverprofile=coverage.out ./...
# The filter runs on the profile rather than on the package list, so every test
# still runs, and the report that CI uploads drops the same packages the floor
# drops.
#
# Warning: never filter with `grep -v`. `grep` exits 1 where it writes no line,
# which ends the recipe on a profile that holds nothing else. `awk` exits 0.
# `index` rather than a regex, because COVERAGE_EXCLUDE holds a slash and `awk`
# reads a regex between slashes of its own.
	@awk -v exclude='$(COVERAGE_EXCLUDE)' 'index($$0, exclude) == 0' coverage.out > coverage.out.filtered \
		&& mv coverage.out.filtered coverage.out
	go tool cover -func=coverage.out
	$(call check_coverage_floor,coverage.out,$(COVERAGE_FLOOR),the framework)
# The harness profile. `-coverpkg` instruments the harness alone, and the whole
# test set runs, so every component test that reaches the harness attributes to
# it. The framework profile above drops these packages, so the two never double
# count.
# `go test -coverpkg` accepts a pattern that measures nothing. This check reports a
# pattern that it cannot list, or that matched no package; the floor reports the rest.
	@packages="$$(go list $(COVERAGE_HARNESS_PACKAGES))"; \
		test $$? -eq 0 \
		|| { echo 'FAIL  COVERAGE_HARNESS_PACKAGES could not be listed'; exit 1; }; \
		test -n "$$packages" \
		|| { echo 'FAIL  COVERAGE_HARNESS_PACKAGES matches no package'; exit 1; }
	go test -count=1 -race -covermode=atomic -coverprofile=$(COVERAGE_HARNESS_PROFILE) \
		-coverpkg=$(COVERAGE_HARNESS_PACKAGES) ./...
	go tool cover -func=$(COVERAGE_HARNESS_PROFILE)
	$(call check_coverage_floor,$(COVERAGE_HARNESS_PROFILE),$(COVERAGE_HARNESS_FLOOR),the test vector harness)

.PHONY: mutation
mutation: ## Run the mutation tests, which change the code and expect a test to fail
# The vector harness and the fixtures are test support, so a change to them says
# nothing about the framework.
# The run needs VALKYRJA_VECTORS_PATH, the same as `test`.
#
# Warning: a busy computer causes false timeouts, so run nothing heavy beside it.
	$(GREMLINS) unleash ./... --exclude-files '^vector/|/fixtures/' \
		--invert-bitwise --invert-loopctrl --timeout-min 30s --output $(MUTATION_REPORT)

.PHONY: fmt
fmt: ## Format the codebase
	$(GOLANGCI_LINT) fmt

.PHONY: fmt-check
fmt-check: ## Fail if the codebase is not formatted
	$(GOLANGCI_LINT) fmt --diff

.PHONY: lint
lint: ## Run golangci-lint (static analysis, security, architecture, dead code)
	$(GOLANGCI_LINT) run

.PHONY: tidy
tidy: ## Tidy module dependencies
	go mod tidy

.PHONY: tidy-check
tidy-check: ## Fail if go.mod / go.sum are not tidy
	go mod tidy -diff

.PHONY: verify
verify: ## Verify dependencies against go.sum
	go mod verify

.PHONY: tools
tools: ## Download the pinned CI tool dependencies
	cd .github/ci/lint && go mod download
	cd .github/ci/gremlins && go mod download

.PHONY: outdated
outdated: ## List direct dependencies with newer versions available
	go list -u -m -f '{{if and .Update (not .Indirect)}}{{.Path}}: {{.Version}} -> {{.Update.Version}}{{end}}' all

.PHONY: update
update: ## Update all dependencies to latest and tidy
	go get -u ./...
	go mod tidy

.PHONY: help
help: ## List available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'
