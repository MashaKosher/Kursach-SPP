#!/bin/sh

# Local run script for bookstore backend without corporate Go settings.
# Usage: sh run_local.sh

env \
  GOWORK=off \
  GOPROXY=direct \
  GONOSUMDB= \
  GONOPROXY= \
  GOPRIVATE= \
  GOFLAGS= \
  GOTOOLCHAIN=auto \
  go run .


