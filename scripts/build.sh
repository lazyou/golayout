#!/bin/bash

CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -a -installsuffix cgo -o release/golayout cmd/main.go
