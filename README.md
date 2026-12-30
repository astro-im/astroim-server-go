# AstroIM Server OpenAPI SDK for Go

Official zero-dependency Go Server SDK for integrating customer backend services with the **AstroTalk IM Server OpenAPI Gateway**.

- **Zero External Dependencies**: Pure Go 1.21+ standard library (`net/http`, `crypto/hmac`, `crypto/sha256`, `encoding/json`).
- **Context-Aware & Thread-Safe**: Every API call accepts `context.Context` for deadlines, cancellation, and tracing.
- **Automatic HMAC-SHA256 Signing**: Signs exact wire query & body bytes (`X-Astro-App-Key`, `X-Astro-Timestamp`, `X-Astro-Nonce`, `X-Astro-Signature`).
- **Safe Rate-Limit Backoff**: Automatically backs off on HTTP `429` (`Retry-After`) and generates a fresh `Timestamp`, `Nonce`, and `Signature`.
- **Zero-Knowledge E2EE Guardrails**: Rejects server-side operations against end-to-end encrypted groups (`encg_*`) and messages (`e2ee-*` / `e2eeg-*`) locally before hitting the network.

## Installation

```bash
go get github.com/astro-im/astroim-server-go@v1.1.5
```

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	astroim "github.com/astro-im/astroim-server-go"
)

func main() {
	client, err := astroim.NewClient(astroim.Config{
		BaseURL: "https://openapi.your-domain.com", // or ASTRO_API_BASE
		// AppKey & ServerSecret automatically fall back to ASTRO_APP_KEY and ASTRO_SERVER_SECRET
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// 1. Issue login token for an authenticated user without password
	ttl := 7200
	token, err := client.Users.IssueToken(ctx, "U10001", &astroim.IssueTokenReq{
		DeviceID:   "server-sso",
		TTLSeconds: &ttl,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("AccessToken:", token.AccessToken)

	// 2. Send a server notification message (non-E2EE conversations only)
	sent, err := client.Messages.Send(ctx, astroim.SendMessageReq{
		SenderUserID:     "system_bot",
		TargetID:         "U10001",
		ConversationType: "SINGLE",
		Content:          "Welcome to AstroTalk!",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("ServerMsgID:", sent.ServerMsgID)
}
```

## Supported Resource APIs

- `client.Users`: `Create`, `List`, `Get`, `UpdateProfile`, `ResetPassword`, `IssueToken`, `RefreshToken`, `Logout`, `ListDevices`, `KickDevice`
- `client.Bans`: `Create`, `List`, `Revoke`, `MuteUser`, `UnmuteUser`
- `client.Groups`: `Create`, `List`, `Get`, `Update`, `Dissolve`, `ListMembers`, `AddMembers`, `RemoveMember`, `MuteAll`, `MuteMember`, `TransferOwner`, `SetMemberRole`
- `client.Messages`: `Send`, `Recall`
- Diagnostics: `client.Healthz(ctx)`, `client.OpenAPISpec(ctx)`

## Security & E2EE Boundary

- Keep `ServerSecret` strictly on trusted backend servers. Never embed `ServerSecret` in mobile, desktop, or browser client applications.
- Transport security relies on HTTPS/TLS between your backend and the AstroTalk OpenAPI Gateway. Transport encryption is distinct from end-to-end encryption (E2EE); E2EE conversations remain zero-knowledge to the server and cannot be read, sent, or modified via Server OpenAPI.

## License

MIT
