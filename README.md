# Aquaculture Water Service

This standard-library HTTP service tracks aquaculture pond water quality and records interventions for ponds needing attention.

## Layout

The service is split into `config`, `domain`, `store`, `validation`, `health`, and `api` packages. `web` is embedded into the binary.

## Run and test

`PORT` selects the listening port and defaults to `8080`.

```text
go build ./...
go test ./...
PORT=8080 go run .
```

Use `GET /healthz`, `GET /api/ponds`, and `POST /api/ponds/pond-01/interventions` with `{"action":"aerate"}`. Empty actions return `400`; interventions on a stable pond return `409`.

## Verification

Verified with `gofmt -w .`, `go build ./...`, and `go test ./...` from the project root. A live instance on `PORT=18181` returned `200` for health, pond collection, `/`, and `/app.js`; `aerate` returned `200` and an empty action returned `400`. The service was stopped in the same smoke operation after the live requests.

## Engineering Notes

养殖水质流程代码按领域模型、校验、状态转换、并发安全存储、审计事件和 HTTP 生命周期分层。请求会保留请求标识并经过恢复与超时保护；状态写入使用版本校验，错误通过可识别的领域错误返回。

除现有接口回归测试外，项目还保留可复用的分页、过滤、策略、工作流和运行健康能力，便于后续扩展而不把业务规则堆积到处理器中。

## Enterprise Layout

```text
.
├── backend/                 # Go module, source code, embedded web assets, Dockerfile
├── database/                # Database extension documentation
├── output/                  # Verification record
├── prompt.txt               # Bugfix task prompt
└── runtime_smoke.json       # Startup contract
```

Health check: `GET /healthz`. API endpoints: `GET /api/ponds` and `POST /api/ponds/{id}/interventions`.
