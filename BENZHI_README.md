基于 Go 实现的 WaveLab 项目，一款水动力试验水池联控服务，负责协调造波、拖车、消波和安全证据。

## Build

The service uses local file persistence and serves the operations pages and JSON endpoints from the Go HTTP server.

```text
go build ./...
WAVELAB_ADDR=127.0.0.1:21244 go run ./cmd/wavelab
```
