from golang:1.27-alpine as build
workdir /src
copy . /src
run go build -o /monitor-api ./cmd/monitor-api

from alpine:3.22
copy --from=build /monitor-api /monitor-api
cmd ["/monitor-api"]