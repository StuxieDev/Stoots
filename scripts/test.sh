#!/bin/sh

set -e

# "-count 1" = run all tests once, ignoring cache; useful for when we're running tests with different database back to back like this
# "-p 1" = run with parallel value of 1 -- in other words, one test at a time
# "./..." = all tests

# run tests with sqlite in-memory database
STOOTS_DB_TYPE="sqlite" STOOTS_DB_ADDRESS=":memory:" go test -tags "netgo osusergo static_build" -count 1 ./...

# run tests with postgres database at either STOOTS_DB_ADDRESS or default localhost
STOOTS_DB_TYPE="postgres" STOOTS_DB_ADDRESS="${STOOTS_DB_ADDRESS:-localhost}" go test -tags "netgo osusergo static_build" -count 1 -p 1 ./...
