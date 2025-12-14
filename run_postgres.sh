#!/bin/sh

# Simple helper script to start Postgres from this project's docker-compose.yml
# Usage: sh run_postgres.sh

PROJECT_ROOT="/Users/mashkakoser/Documents/Uni/SPPKursach"

cd "$PROJECT_ROOT" || {
  echo "Failed to cd to $PROJECT_ROOT"
  exit 1
}

docker compose \
  -f "$PROJECT_ROOT/docker-compose.yml" \
  -p bookstore \
  up -d postgres


