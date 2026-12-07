![Laravel Go OneSignal](banners/laravel-go-onesignal.png)

# Laravel Go OneSignal

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-onesignal?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-onesignal/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-onesignal/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-onesignal/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-onesignal?style=flat-square)](LICENSE.md)

[OneSignal](https://documentation.onesignal.com/reference) API client for [Laravel for Go](https://go.laravel.com): push, email and SMS notifications, segments, users, templates and app info.

Go port of [jeffersongoncalves/laravel-onesignal](https://github.com/jeffersongoncalves/laravel-onesignal).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-onesignal
```

```go
import onesignal "github.com/jeffersongoncalves/laravel-go-onesignal"

laravel.Options{
	Packages: []laravel.Package{onesignal.New()},
}
```

| Env | Default | |
|---|---|---|
| `ONESIGNAL_APP_ID` | | App ID |
| `ONESIGNAL_REST_API_KEY` | | REST API key, sent as `Authorization: Basic <key>` |
| `ONESIGNAL_API_URL` | `https://api.onesignal.com` | |

## Usage

```go
one := onesignal.From(ctx)

one.Send(ctx, onesignal.Notification{Message: "Hello", Heading: "Hi"}) // to "Subscribed Users"
one.Send(ctx, onesignal.Notification{
	Message: "Order shipped",
	Aliases: map[string]any{"external_id": []string{"u1"}}, Channel: "push",
	URL:     "https://acme.com/orders/42", Data: map[string]any{"order": 42}, TTL: 3600,
})
one.Send(ctx, onesignal.Notification{Message: "Hi", Emails: []string{"ann@acme.com"}})
one.Send(ctx, onesignal.Notification{Message: "Sale", Segments: []string{"VIP"}, SendAfter: "2026-12-24 09:00:00 GMT-0300"})

one.Notifications(ctx, 50, 0)
one.Notification(ctx, "n1")
one.Cancel(ctx, "n1") // a scheduled one

one.Segments(ctx, 50, 0)
one.CreateSegment(ctx, "Active", nil) // nil filters: session_count > 0
one.DeleteSegment(ctx, "seg_1")

one.CreateUser(ctx, "u1", "ann@acme.com", map[string]any{"plan": "pro"})
one.User(ctx, "u1", "external_id")
one.DeleteUser(ctx, "u1", "external_id")

one.Templates(ctx, 50, 0)
one.Template(ctx, "t1")
one.CreateTemplate(ctx, "Welcome", "Welcome aboard", "Hi")

one.AppInfo(ctx)
one.Request(ctx, "GET", "/api/v1/apps", nil, nil) // any other endpoint
```

Texts are sent as English (`en`). Errors come back as `error`: `*APIError` with OneSignal's first error, the status and the body, or the HTTP error. `onesignal.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
