# PostShiba Go

> [!NOTE]
> [PostShiba skills](https://github.com/postshiba/postshiba-skills) connect agents to MCP for first send, domains, inboxes, and sandbox mail.

Go client for the PostShiba API.

## Installation

```sh
go get github.com/postshiba/postshiba-go
```

This module is not on a package registry yet. Install from GitHub.

## How It Works

`NewClient` sends JSON to `https://app.postshiba.com/api/v1` with a Bearer token. Team-scoped paths use `WithTeamID`. `GET /users/me` does not return a team id, so the client will not guess one.

## Send an email

```go
client := postshiba.NewClient(os.Getenv("POSTSHIBA_API_KEY"), postshiba.WithTeamID("KjkAJW"))

res, err := client.EmailsSend(ctx, map[string]any{
	"from":    "hello@mail.example.com",
	"to":      []string{"you@example.com"},
	"subject": "PostShiba test",
	"text":    "hello from PostShiba",
	"html":    "<p>hello from PostShiba</p>",
})
```

Pass a cluster id to pin `X-Capsule-Cluster-Id`. Omit it and the header is not sent.

```go
res, err := client.EmailsSend(ctx, body, &postshiba.SendOptions{ClusterID: "NmQpXr"})
```

Send a published template. `EmailsSend` takes the same opaque body. There is no `SendTemplate` method.

```go
res, err := client.EmailsSend(ctx, map[string]any{
	"to": []string{"you@example.com"},
	"template": map[string]any{
		"id":        "welcome",
		"variables": map[string]any{"name": "Ada"},
	},
})
```

Cluster send can set `Idempotency-Key` and `"sandbox": true`.

```go
res, err := client.EmailsSendOnCluster(ctx, "NmQpXr", body, &postshiba.SendOnClusterOptions{
	IdempotencyKey: "idem-1",
	Sandbox:        true,
})
```

## Send a calendar invitation

Use UTF-8 calendar text in `ics` and match its `METHOD` (`REQUEST`, `CANCEL` or `REPLY`). An `.ics` in `attachments` stays a file.

```go
res, err := client.EmailsSend(ctx, map[string]any{
    "from": "hello@mail.example.com", "to": []string{"you@example.com"},
    "subject": "Team meeting", "text": "Join us for the team meeting.",
    "calendar": map[string]string{"method": "REQUEST", "content": string(ics)},
})
```

## Send in bulk

Send up to 1,000 `messages` in one request. Each has `to`, an optional `name`, `variables`, and `unique_args`. Liquid such as `{{ name }}` works in `subject`, `html`, `text`, `reply_to`, and header values. Pass `SendOptions` to pin a cluster.

```go
res, err := client.EmailsSendBulk(ctx, map[string]any{
	"from":     "Party <hello@mail.example.com>",
	"subject":  "{{ name }}, you're invited",
	"html":     "<p>RSVP at {{ rsvp_url }}</p>",
	"text":     "RSVP at {{ rsvp_url }}",
	"reply_to": "rsvp+{{ guest_id }}@inbox.example.com",
	"headers": map[string]any{
		"List-Unsubscribe":      "<{{ unsubscribe_url }}>",
		"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
	},
	"unique_args": map[string]any{"event_id": "evt_1"},
	"reference":   "invites-2026-11-28",
	"messages": []map[string]any{
		{
			"to":   "ada@example.com",
			"name": "Ada",
			"variables": map[string]any{
				"guest_id":        "g1",
				"rsvp_url":        "https://example.com/r/g1",
				"unsubscribe_url": "https://example.com/u/g1",
			},
			"unique_args": map[string]any{"invite_id": "inv_1"},
		},
	},
})

batches, err := client.EmailsListBulk(ctx, &postshiba.ListBulkOptions{Reference: "invites-2026-11-28"})
batch, err := client.EmailsGetBulk(ctx, "bLkSnD")
```

Bulk sends take no `Idempotency-Key`. If a request times out, check `EmailsListBulk` for its `reference` before sending again.

## API

### Users

```go
me, err := client.UsersMe(ctx)
```

### Clusters

```go
clusters, err := client.ClustersList(ctx)
cluster, err := client.ClustersGet(ctx, "NmQpXr")
cluster, err := client.ClustersCreate(ctx, map[string]any{
	"cluster": map[string]any{"name": "edge", "size": "small", "region": "manual", "plan": "nano"},
})
cluster, err := client.ClustersUpdate(ctx, "NmQpXr", map[string]any{
	"cluster": map[string]any{"plan": "small"},
})
cluster, err := client.ClustersSuspend(ctx, "NmQpXr")
cluster, err := client.ClustersResume(ctx, "NmQpXr")
cluster, err := client.ClustersDelete(ctx, "NmQpXr")
cluster, err := client.ClustersBoost(ctx, "NmQpXr", map[string]any{"sku": "small_to_large"})
cluster, err := client.ClustersExtendBoost(ctx, "NmQpXr", map[string]any{"idempotency_key": "extend-1"})
cluster, err := client.ClustersCancelBoost(ctx, "NmQpXr")
cluster, err := client.ClustersReactivate(ctx, "NmQpXr")
cluster, err := client.ClustersSetAutoBoost(ctx, "NmQpXr", map[string]any{"sku": "small_to_medium", "monthly_limit": 3})
```

### Network

```go
ips, err := client.NetworkList(ctx)
ip, err := client.NetworkCreate(ctx, map[string]any{"ip_address_id": "IpQwEr", "cluster_id": "NmQpXr"})
ip, err := client.NetworkAssign(ctx, map[string]any{"ip_address_id": "IpQwEr", "cluster_id": "NmQpXr"})
ip, err := client.NetworkUnassign(ctx, map[string]any{"ip_address_id": "IpQwEr", "cluster_id": "NmQpXr"})
ip, err := client.NetworkSwitch(ctx, map[string]any{"ip_address_id": "IpQwEr", "cluster_id": "NmQpXr"})
ip, err := client.NetworkRelease(ctx, map[string]any{"ip_address_id": "IpQwEr"})
ip, err := client.NetworkWarmup(ctx, map[string]any{"ip_address_id": "IpQwEr", "warmup_mode": "slow"})
```

### IP pools

```go
pools, err := client.IPPoolsList(ctx, &postshiba.IPPoolsListOptions{Classification: "bulk"})
pool, err := client.IPPoolsGet(ctx, "PoOlIp")
pool, err := client.IPPoolsCreate(ctx, map[string]any{"name": "site_123", "classification": "bulk", "warmup_overflow": true})
pool, err := client.IPPoolsUpdate(ctx, "PoOlIp", map[string]any{"name": "site_123_bulk", "warmup_overflow": false})
pool, err := client.IPPoolsAddIP(ctx, "PoOlIp", map[string]any{"ip_address_id": "IpQwEr", "weight": 100})
pool, err := client.IPPoolsRemoveIP(ctx, "PoOlIp", map[string]any{"ip_address_id": "IpQwEr"})
pool, err := client.IPPoolsAttach(ctx, "PoOlIp", map[string]any{"cluster_id": "NmQpXr"})
pool, err := client.IPPoolsDetach(ctx, "PoOlIp", map[string]any{"cluster_id": "NmQpXr"})
_, err = client.IPPoolsDelete(ctx, "PoOlIp")
```

### Sending domains

```go
domains, err := client.SendingDomainsList(ctx)
domain, err := client.SendingDomainsGet(ctx, "HsVtYk")
domain, err := client.SendingDomainsCreate(ctx, map[string]any{
	"sending_domain": map[string]any{"name": "mail.example.com", "tenant_id": "WbLcFd"},
})
domain, err := client.SendingDomainsUpdate(ctx, "HsVtYk", map[string]any{
	"sending_domain": map[string]any{"dkim_selector": "s1", "dkim_manual": true},
})
domain, err := client.SendingDomainsRefresh(ctx, "HsVtYk")
domain, err := client.SendingDomainsVerify(ctx, "HsVtYk")
domain, err := client.SendingDomainsSuspend(ctx, "HsVtYk")
domain, err := client.SendingDomainsResume(ctx, "HsVtYk")
domain, err := client.SendingDomainsMakePrimary(ctx, "HsVtYk")
domain, err := client.SendingDomainsFlushQueue(ctx, "HsVtYk")
domain, err := client.SendingDomainsMove(ctx, "HsVtYk", map[string]any{
	"sending_domain": map[string]any{"tenant_id": "WbLcFd"},
})
check, err := client.SendingDomainsCanISendThis(ctx, "HsVtYk")
report, err := client.SendingDomainsCanISendThisResult(ctx, "HsVtYk", "tok_cist")
_, err = client.SendingDomainsDelete(ctx, "HsVtYk")
```

### Tenants

```go
tenants, err := client.TenantsList(ctx)
tenant, err := client.TenantsGet(ctx, "WbLcFd")
tenant, err := client.TenantsCreate(ctx, map[string]any{
	"tenant": map[string]any{"name": "Acme Florist"},
})
tenant, err := client.TenantsUpdate(ctx, "WbLcFd", map[string]any{
	"tenant": map[string]any{"suppress_hard_bounces": false},
})
tenant, err := client.TenantsSuspend(ctx, "WbLcFd")
tenant, err := client.TenantsResume(ctx, "WbLcFd")
_, err = client.TenantsDelete(ctx, "WbLcFd")
```

### Inboxes

```go
inboxes, err := client.InboxesList(ctx)
inbox, err := client.InboxesGet(ctx, "PqRzMn")
inbox, err := client.InboxesCreate(ctx, map[string]any{
	"inbox": map[string]any{
		"name":        "agent",
		"webhook_url": "https://hooks.example.com/mail",
		"host":        "inbound.example.com",
		"forward_to":  "you@example.com",
	},
})
inbox, err := client.InboxesVerify(ctx, "PqRzMn")
inbox, err := client.InboxesUpdate(ctx, "PqRzMn", map[string]any{
	"inbox": map[string]any{"webhook_url": "https://hooks.example.com/mail", "webhook_format": "json"},
})
inbox, err := client.InboxesDelete(ctx, "PqRzMn")
```

### Messages

```go
messages, err := client.MessagesList(ctx, "PqRzMn")
message, err := client.MessagesGet(ctx, "PqRzMn", "GxTyVu")
file, err := client.MessagesDownloadAttachment(ctx, "PqRzMn", "GxTyVu", 1)
```

### Outbound messages

```go
sent, err := client.OutboundMessagesList(ctx, &postshiba.OutboundMessagesListOptions{Q: "receipt", Limit: 25})
msg, err := client.OutboundMessagesGet(ctx, "OuTbMs")
source, err := client.OutboundMessagesRaw(ctx, "OuTbMs")
file, err := client.OutboundMessagesDownloadAttachment(ctx, "OuTbMs", 1)

retention, err := client.OutboundRetentionGet(ctx)
retention, err := client.OutboundRetentionUpdate(ctx, map[string]any{
	"team": map[string]any{"outbound_retention_days": 45},
})
```

`OutboundMessagesRaw` returns the `message/rfc822` source as a string.

### DKIM signing

```go
dkim, err := client.DKIMSigningGet(ctx)
dkim, err := client.DKIMSigningUpdate(ctx, map[string]any{
	"team": map[string]any{"sign_with_primary_domain": false},
})
```

### Events

```go
events, err := client.EventsListTeam(ctx)
events, err := client.EventsList(ctx, "NmQpXr")
event, err := client.EventsGet(ctx, "JkLmNp")
```

### Recipients, analytics, and status

```go
recipient, err := client.RecipientsGet(ctx, "dest@example.com")
compare := true
report, err := client.AnalyticsGet(ctx, &postshiba.AnalyticsOptions{
	Since:     "2026-09-15T12:00:00Z",
	Until:     "2026-09-16T12:00:00Z",
	Dimension: "mx_provider",
	Compare:   &compare,
})
status, err := client.StatusGet(ctx)
```

Query options left empty are not sent.

### Planned sends

```go
plans, err := client.PlannedSendsList(ctx)
plan, err := client.PlannedSendsGet(ctx, "PlAnSd")
plan, err := client.PlannedSendsCreate(ctx, map[string]any{
	"planned_send": map[string]any{
		"cluster_id":      "NmQpXr",
		"volume_per_hour": 500,
		"scheduled_for":   "2026-09-21T09:00:00Z",
		"name":            "Launch",
	},
})
plan, err := client.PlannedSendsCancel(ctx, "PlAnSd")
```

### SMTP credentials

```go
cred, err := client.SMTPCredentialsCreate(ctx, "NmQpXr", map[string]any{
	"smtp_credential": map[string]any{"tenant_id": "WbLcFd"},
})
_, err = client.SMTPCredentialsDelete(ctx, "NmQpXr", "RvWsXq")
cred, err := client.SMTPCredentialsEnable(ctx, "NmQpXr", "RvWsXq")
```

The password is present on create only.

### Webhooks

```go
hooks, err := client.WebhooksList(ctx)
hook, err := client.WebhooksGet(ctx, "CdFgHj")
hook, err := client.WebhooksCreate(ctx, map[string]any{
	"webhook_endpoint": map[string]any{
		"url":         "https://hooks.example.com/capsule",
		"event_types": []string{"delivered", "bounce"},
		"cluster_id":  "NmQpXr",
	},
})
hook, err = client.WebhooksUpdate(ctx, "CdFgHj", map[string]any{
	"webhook_endpoint": map[string]any{
		"enabled":     false,
		"event_types": []string{"delivered", "bounce"},
	},
})
_, err = client.WebhooksDelete(ctx, "CdFgHj")
result, err := client.WebhooksSendTest(ctx, "CdFgHj")
```

The secret is present on get and create. It is omitted on list and update.

### Templates

```go
templates, err := client.TemplatesList(ctx)
tpl, err := client.TemplatesGet(ctx, "welcome")
tpl, err := client.TemplatesCreate(ctx, map[string]any{
	"email_template": map[string]any{
		"name":    "Welcome",
		"alias":   "welcome",
		"subject": "Hi {{ name }}",
		"html":    "<p>Hi {{ name }}</p>",
	},
})
tpl, err := client.TemplatesUpdate(ctx, "TpLmQr", map[string]any{
	"email_template": map[string]any{"subject": "Welcome, {{ name }}"},
})
tpl, err := client.TemplatesPublish(ctx, "TpLmQr")
tpl, err := client.TemplatesDuplicate(ctx, "TpLmQr")
_, err = client.TemplatesDelete(ctx, "TpLmQr")
```

Send uses the published snapshot. `TemplatesGet` and member routes accept the public id or the alias.

### Suppressions

```go
rows, err := client.SuppressionsList(ctx)
row, err := client.SuppressionsCreate(ctx, map[string]any{
	"suppression": map[string]any{"email": "blocked@example.com", "tenant_id": "WbLcFd"},
})
row, err := client.SuppressionsImport(ctx, map[string]any{
	"emails":    []string{"blocked@example.com", "old@example.com"},
	"tenant_id": "WbLcFd",
})
_, err = client.SuppressionsDelete(ctx, "YtReWq")
res, err := client.SuppressionsBulkDelete(ctx, map[string]any{
	"emails":    []string{"blocked@example.com", "old@example.com"},
	"reason":    "bounce",
	"tenant_id": "WbLcFd",
	"before":    "2026-02-01T00:00:00Z",
})
```

### Firewall

```go
fw, err := client.FirewallGet(ctx)
fw, err := client.FirewallUpdate(ctx, map[string]any{
	"firewall": map[string]any{"enabled_checks": []string{"temp_providers", "plus_addressing"}},
})
entry, err := client.FirewallAddEntry(ctx, map[string]any{
	"firewall_entry": map[string]any{"list": "deny", "value": "mailinator.com"},
})
_, err = client.FirewallDeleteEntry(ctx, "PqRzMn")
```

### ShieldShiba sites

```go
sites, err := client.ShieldSitesList(ctx)
site, err := client.ShieldSitesGet(ctx, "ShLdSt")
site, err := client.ShieldSitesCreate(ctx, map[string]any{
	"shield_site": map[string]any{
		"name":              "Signup",
		"allowed_hostnames": "acme.com, app.acme.com",
		"block_hosting":     true,
		"block_free_email":  false,
	},
})
site, err := client.ShieldSitesUpdate(ctx, "ShLdSt", map[string]any{
	"shield_site": map[string]any{"block_free_email": true},
})
site, err := client.ShieldSitesRotateSecret(ctx, "ShLdSt")
_, err = client.ShieldSitesDelete(ctx, "ShLdSt")
```

### Support tickets

```go
all := true
tickets, err := client.SupportTicketsList(ctx, &postshiba.SupportTicketsListOptions{All: &all})
ticket, err := client.SupportTicketsGet(ctx, "SuPtKt")
ticket, err := client.SupportTicketsCreate(ctx, map[string]any{
	"support_ticket": map[string]any{
		"subject":  "Forwarded mail bounces with SPF fail",
		"category": "receiving",
		"body":     "Mail forwarded from our Google Workspace support address bounces with 550 5.7.1 SPF fail.",
	},
})
ticket, err := client.SupportTicketsReply(ctx, "SuPtKt", map[string]any{
	"support_ticket_message": map[string]any{"body": "It still bounces for mail from example.com."},
})
```

## Verify webhooks

HMAC-SHA256 of `{timestamp}.{rawBody}` compared to `X-Capsule-Signature`. A `sha256=` prefix is stripped.

```go
err := postshiba.VerifyWebhook(secret, timestamp, signature, rawBody)
```

## Errors and throttling

Non-2xx responses return `*postshiba.Error` with `Err`, `Field`, and `Message`. `Err` is the JSON `error` key. Go uses `Error()` for the error interface.

```go
var apiErr *postshiba.Error
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.Err, apiErr.Field, apiErr.Message)
}
```

A `429` response with `error` `throttled` means the cluster hit its hourly send limit. Do not retry that send immediately. Immediate retries hit the same cap. Wait until the next hour. The client does not delay for you. In a queued worker, check `apiErr.Err == "throttled"` before sending again.

A team-scoped call without `WithTeamID` returns an error. The client does not read a team id from `UsersMe`.

## Contributing

```sh
go test ./...
```
