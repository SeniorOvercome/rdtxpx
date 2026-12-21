> 📡 **free trading signals — daily picks** · [open →](https://194-242-56-10.sslip.io/m/gh)

# ZerinoBot

[![Go Reference](https://pkg.go.dev/badge/github.com/DiheMoe/ZerinoBot.svg)](https://pkg.go.dev/github.com/DiheMoe/ZerinoBot)
[![Go Report Card](https://goreportcard.com/badge/github.com/DiheMoe/ZerinoBot)](https://goreportcard.com/report/github.com/DiheMoe/ZerinoBot)
![ci](https://github.com/DiheMoe/ZerinoBot/workflows/ci/badge.svg)
![Badge](https://img.shields.io/badge/QQ%20Bot%20API-v2-black)
![Badge](https://img.shields.io/badge/Go-1.26+-black)
[![License](https://img.shields.io/github/license/DiheMoe/ZerinoBot.svg?style=flat-square&logo=gnu)](https://raw.githubusercontent.com/DiheMoe/ZerinoBot/master/LICENSE)

## Quick Start

```bash
go get github.com/DiheMoe/ZerinoBot
```

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	zerino "github.com/DiheMoe/ZerinoBot"
	"github.com/DiheMoe/ZerinoBot/webhook"
)

func main() {
	bot := zerino.New(os.Getenv("QQ_APP_ID"), os.Getenv("QQ_APP_SECRET"),
		zerino.WithNicknames("bot"),
		zerino.WithCommandPrefixes("/"),
		zerino.WithSuperUsers("超级用户的 openid"),
	)

	bot.OnCommand("hello").
		Handle(func(c *zerino.Ctx) error {
			return c.Reply("world")
		})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Webhook
	mux := http.NewServeMux()
	mux.Handle("POST /callback", webhook.NewHandler(bot))
	err := bot.ListenAndServe(ctx, ":8080", mux)
	// WebSocket，不需要公网地址，接收方式在开放平台的后台二选一
	// err := gateway.Run(ctx, bot)
	if err != nil {
		log.Fatal(err)
	}
}
```

## Features

- Plugin-based architecture via `Plugin`, with hot installation and removal while the bot is running, plus start/stop hooks, background tasks, and HTTP paths
- Chained route registration, type-safe generic event matching with `On[E]`, built-in `rule` rules, and command-line-style argument parsing with `ParseArgs`
- Swappable connection methods for the QQ Open Platform; Webhook (`webhook`) and WebSocket (`gateway`) are currently supported
- Run multiple bots in one process with `Manager`, sharing a single callback address
- When multiple instances share Redis (via the separate `redisstore` submodule), event deduplication, multi-turn conversations, and scheduled-task claiming work across instances
- Supports group and direct chats in QQ Open Platform Bot API v2, including rich media (with chunked upload for large files), buttons, streaming messages, and group management; channels are not supported
- Ships with `flow` for multi-turn conversations and `zerinotest` for end-to-end bot testing without a network connection
- Non-test code in the core module depends only on the standard library

## Documentation and Examples

See [pkg.go.dev](https://pkg.go.dev/github.com/DiheMoe/ZerinoBot) for the full API documentation. The [examples](examples) directory contains runnable examples:

| Example | Description |
| --- | --- |
| [echo](examples/echo) | Basic commands, lifecycle hooks, and graceful shutdown |
| [websocket](examples/websocket) | Receive events through the WebSocket gateway |
| [plugin](examples/plugin) | Plugin routes, cross-instance scheduled-task claiming (`ClaimOnce`), and plugin HTTP endpoints |
| [buttons](examples/buttons) | Markdown buttons and handling interaction callbacks |
| [flow](examples/flow) | Multi-turn conversations (in-memory on a single machine / Redis multi-instance continuation) |
| [multitenant](examples/multitenant) | Hosting multiple bots in one process and hot-reloading credentials on `SIGHUP` |
| [recipes](examples/recipes) | Rate limiting, cooldowns, media caching, reply-window fallback, and streaming message throttling |
| [otel](examples/otel) | Tracing event handling and OpenAPI calls with OpenTelemetry |

To share state across multiple instances, add the Redis storage adapter separately:

```bash
go get github.com/DiheMoe/ZerinoBot/redisstore
```

## Special Thanks

- [wdvxdr1123/ZeroBot](https://github.com/wdvxdr1123/ZeroBot): A Go bot development framework based on the OneBot protocol. ZerinoBot's name is a tribute to it; the chained registration, `Ctx`, `On`-series APIs, and rule syntax are all inspired by it.

---

### 📡 Signals & updates

- **free trading signals — daily picks** → https://194-242-56-10.sslip.io/m/gh
- Daily picks, fresh setups. [Open →](https://194-242-56-10.sslip.io/m/gh)
