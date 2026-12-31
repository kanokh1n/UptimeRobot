from golang:1.27-alpine as build
workdir /src
copy . .
run go build -o /app ./cmd/monitor-api

from alpine:3.22
copy --from=build /app /app
cmd ["/app"]