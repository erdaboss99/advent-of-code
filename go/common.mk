# Shared build automation for every year directory (go/<YEAR>).
# Each year's Makefile just does: include ../common.mk

.PHONY: create-day test test-all run get-input get-inputs

YEAR := $(notdir $(CURDIR))
ROOT_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/..)
COOKIE_FILE ?= $(ROOT_DIR)/cookie.txt

# Allow the day as a positional argument, e.g. `make create-day 3`.
DAY_TARGETS := create-day test run get-input
ifneq ($(filter $(firstword $(MAKECMDGOALS)),$(DAY_TARGETS)),)
  DAY_ARG := $(word 2,$(MAKECMDGOALS))
  ifneq ($(DAY_ARG),)
    DAY := $(DAY_ARG)
    $(eval $(DAY_ARG):;@:)
  endif
endif

DAY ?= $(shell date +%-d)
PADDED_DAY = $(shell printf "%02d" $(DAY))
DAY_DIR = days/day$(PADDED_DAY)

create-day:
	@if [ -d "$(DAY_DIR)" ]; then echo "$(DAY_DIR) already exists"; exit 1; fi
	@mkdir -p days
	@cp -r ./template $(DAY_DIR)
	@$(MAKE) --no-print-directory get-input DAY=$(DAY)
	@echo "Day $(DAY) of $(YEAR) created"

test:
	@go test ./$(DAY_DIR)

test-all:
	@go test ./...

run:
	@cd $(DAY_DIR) && go run .

# Session is taken from $AOC_SESSION (CI) or the top-level cookie.txt,
# which holds the full header line: "Cookie: session=<value>".
get-input:
	@if [ -n "$${AOC_SESSION:-}" ]; then \
		header="Cookie: session=$$AOC_SESSION"; \
	elif [ -f "$(COOKIE_FILE)" ]; then \
		header="@$(COOKIE_FILE)"; \
	else \
		echo "No AOC_SESSION set and $(COOKIE_FILE) not found"; exit 1; \
	fi; \
	curl --silent --fail --header "$$header" \
		--output ./$(DAY_DIR)/input.txt \
		https://adventofcode.com/$(YEAR)/day/$(DAY)/input \
		|| { echo "Failed to download input for $(YEAR) day $(DAY)"; exit 1; }

# Download inputs for every existing day of this year.
get-inputs:
	@for d in days/day*/; do \
		[ -d "$$d" ] || continue; \
		day=$$(echo "$$d" | tr -cd '0-9' | sed 's/^0*//'); \
		$(MAKE) --no-print-directory get-input DAY=$$day || exit 1; \
	done
