SHELL := /bin/bash

test:
	go test -cover $(shell go list ./... | grep -v /cmd/ ) -v -coverprofile=coverage.txt -covermode=atomic
	go tool cover -html=coverage.txt -o coverage.html

lint:
	golangci-lint run

update:
	pinact run -u

cov:
	go install github.com/itsubaki/gocov@latest
	gocov
	open coverage.html

vet:
	go vet ./...

bench:
	go test -bench . ./... --benchmem

doc:
	godoc -http=:6060

pprof:
	go tool pprof -http=:8080 cpu.prof

shor:
	go run cmd/shor/main.go --N 35 -t 7
	go run cmd/shor/main.go --N 15 -t 3 --explicit

grover:
	go run cmd/grover/main.go -top 8

htcover:
	go run cmd/htcover/main.go -seq

counting:
	go run cmd/counting/main.go -t 7 -top 8

chsh:
	go run cmd/chsh/main.go

bb84:
	go run cmd/bb84/main.go --n 10000
	go run cmd/bb84/main.go --n 10000 --attack

