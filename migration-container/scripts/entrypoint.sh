#!/bin/bash

sleep 2

seqwall staircase \
  --postgres-url="postgresql://${POSTGRES_USER}:${POSTGRES_PASSWORD}@postgres-container:${POSTGRES_PORT}/app_test?sslmode=disable" \
  --migrations-path=/migrations \
  --upgrade='/scripts/up.sh {current_migration}' \
  --downgrade='/scripts/down.sh' \
  --migrations-extension=.up.sql

SEQWALL_EXIT_CODE=$?

if [ $SEQWALL_EXIT_CODE -ne 0 ]; then
  echo "seqwall staircase failed"
  exit 1
fi


migrate -source=file://migrations \
  -database="postgresql://${POSTGRES_USER}:${POSTGRES_PASSWORD}@postgres-container:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=disable" \
  goto "$MIGRATION_VERSION"