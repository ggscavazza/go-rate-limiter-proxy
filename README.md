<div align="center">

# `go-rate-limiter-proxy` — Reverse Proxy with Token Bucket Rate Limiting

**Go `httputil.ReverseProxy` · Per-Key Token Bucket (`27.54 ns/op`) · `X-RateLimit-*` & `Retry-After` Headers · Docker Compose**

[![CI](https://img.shields.io/badge/CI-GitHub%20Actions-2088FF?style=flat-square&logo=githubactions&logoColor=white)](./.github/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)

</div>

---

## 🇺🇸 English
Zero-dependency Go reverse proxy / API gateway enforcing per-API-key or per-IP **Token Bucket** rate limits with HTTP `429` + `X-RateLimit-Limit`, `X-RateLimit-Remaining`, and `Retry-After` headers.

```bash
go test -race -bench=. ./...   # BenchmarkTokenBucketAllow-12: 27.54 ns/op
docker compose up --build      # Proxy on http://localhost:8090
```

## 🇵🇹/🇧🇷 Português
Reverse proxy / API gateway em Go puro com rate limiting **Token Bucket** por API key ou IP, retornando HTTP `429` com headers `X-RateLimit-*` e `Retry-After`.

```bash
go test -race -bench=. ./...   # BenchmarkTokenBucketAllow-12: 27.54 ns/op
docker compose up --build      # Proxy em http://localhost:8090
```
