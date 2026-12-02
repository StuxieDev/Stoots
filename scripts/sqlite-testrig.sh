#!/bin/bash
set -ex

rm -f /tmp/sqlite.db

env \
STOOTS_DB_TYPE=sqlite \
STOOTS_DB_ADDRESS=/tmp/sqlite.db \
STOOTS_LOG_LEVEL=trace \
STOOTS_PORT=${STOOTS_DB_PORT:-${RANDOM}} \
go run -v -tags='debug nopostgres' ./cmd/stoots testrig start