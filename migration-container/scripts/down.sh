#! /bin/bash

migrate -source=file://migrations \
  -database "postgresql://${POSTGRES_USER}:${POSTGRES_PASSWORD}@postgres-container:${POSTGRES_PORT}/app_test?sslmode=disable" \
  down 1