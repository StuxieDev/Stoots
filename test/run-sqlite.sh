#!/bin/sh

set -e

# Ensure test args are set.
ARGS=${@}; [ -z "$ARGS" ] && \
ARGS='./...'

# Run the SQLite tests.
STOOTS_DB_TYPE=sqlite \
STOOTS_DB_ADDRESS=':memory:' \
go test ${ARGS}