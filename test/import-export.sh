#!/bin/bash

set -ex

HOST='localhost:8080'
ADDR='127.0.0.1'
PORT='8080'
DB="$(mktemp)"
STORAGE="$(mktemp -d)"
EXPORT="$(mktemp --suffix '.json')"

_kill() {
    pid=$(pidof stoots) \
    || return # i.e. not running
    kill -$1 $pid
}

stoots() {
    env \
    STOOTS_HOST=$HOST \
    STOOTS_PROTOCOL='http' \
    STOOTS_BIND_ADDRESS=$ADDR \
    STOOTS_PORT=$PORT \
    STOOTS_DB_TYPE='sqlite' \
    STOOTS_DB_ADDRESS=$DB \
    STOOTS_STORAGE_BACKEND='local' \
    STOOTS_STORAGE_LOCAL_BASE_PATH=$STORAGE \
    STOOTS_WEB_ASSET_BASE_DIR='./web/assets' \
    STOOTS_WEB_TEMPLATE_BASE_DIR='./web/template' \
    go run ./cmd/stoots ${@}
}

# Cleanup instance, database file, export file, storage on exit
trap "_kill 9; rm -f $DB; rm -f $EXPORT; rm -rf $STORAGE" exit

# Ensure server runs once
# to create instance account
gotosocial server start &

# Kill server
sleep 5
_kill 15
sleep 5

# Iterate list of usernames
for username in scoobert \
                shaggy \
                daphne \
                velma \
                fred \
                scrappy; do # hahaha

    # Create account for each username
    stoots admin account create \
        --username ${username} \
        --password 'sh1t_tiEr_Password Zomg123!' \
        --email ${username}@example.com

    # Confirm each of the accounts
    stoots admin account confirm \
        --username ${username}
done

# Export current gts database to file
stoots admin export --path "$EXPORT" \
    || echo 'failed exporting to file'

# Clear database
rm -f $DB
touch $DB

# Import current gts database from file
stoots admin import --path "$EXPORT" \
    || echo 'failed importing from file'

# Ensure server can restart
{ stoots server start \
    || echo 'post-import failure'
} &

# Kill server
sleep 5
_kill 15
sleep 5

exit 0