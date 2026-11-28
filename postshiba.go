// Package postshiba is a client for the PostShiba API.
// Version 0.1.0
package postshiba

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const defaultBaseURL = "https://app.postshiba.com"

// Client calls the PostShiba HTTP API.
type Client struct {
	apiKey  string
	baseURL string
	teamID  string
	http    *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the default API host.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithTeamID sets the team used for team-scoped paths.
func WithTeamID(teamID string) Option {
	return func(c *Client) {
		c.teamID = teamID
	}
}

// NewClient builds a client. TeamID is required for team-scoped paths.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		http:    http.DefaultClient,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Error is a non-2xx API response.
// Err is the JSON "error" key. Go reserves Error() for the error interface.
type Error struct {
	Err     string `json:"error"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Err
}

// SendOptions pins emails.send to a cluster via X-Capsule-Cluster-Id.
type SendOptions struct {
	ClusterID string
}

// SendOnClusterOptions adds Idempotency-Key and sandbox to a cluster send.
type SendOnClusterOptions struct {
	IdempotencyKey string
	Sandbox        bool
}

func (c *Client) requireTeamID() (string, error) {
	if c.teamID == "" {
		return "", errors.New("team id is required")
	}
	return c.teamID, nil
}

func (c *Client) teamsPath(suffix string) (string, error) {
	teamID, err := c.requireTeamID()
	if err != nil {
		return "", err
	}
	return "/api/v1/teams/" + teamID + suffix, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, extra http.Header) (any, error) {
	raw, err := c.doRaw(ctx, method, path, body, extra)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) doRaw(ctx context.Context, method, path string, body any, extra http.Header) ([]byte, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, rdr)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, vs := range extra {
		for _, v := range vs {
			req.Header.Set(k, v)
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &Error{}
		_ = json.Unmarshal(raw, apiErr)
		return nil, apiErr
	}
	return raw, nil
}

func (c *Client) UsersMe(ctx context.Context) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/users/me", nil, nil)
}

func (c *Client) EmailsSend(ctx context.Context, body any, opts ...*SendOptions) (any, error) {
	var extra http.Header
	if len(opts) > 0 && opts[0] != nil && opts[0].ClusterID != "" {
		extra = http.Header{"X-Capsule-Cluster-Id": {opts[0].ClusterID}}
	}
	return c.do(ctx, http.MethodPost, "/api/v1/emails", body, extra)
}

func (c *Client) EmailsSendOnCluster(ctx context.Context, clusterID string, body map[string]any, opts *SendOnClusterOptions) (any, error) {
	path, err := c.teamsPath("/clusters/" + clusterID + "/sends")
	if err != nil {
		return nil, err
	}
	payload := body
	var extra http.Header
	if opts != nil {
		if opts.Sandbox {
			payload = cloneMap(body)
			payload["sandbox"] = true
		}
		if opts.IdempotencyKey != "" {
			extra = http.Header{"Idempotency-Key": {opts.IdempotencyKey}}
		}
	}
	return c.do(ctx, http.MethodPost, path, payload, extra)
}

func (c *Client) ClustersList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/clusters")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) ClustersGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/clusters/"+id, nil, nil)
}

func (c *Client) ClustersCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/clusters")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) ClustersUpdate(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPatch, "/api/v1/clusters/"+id, body, nil)
}

func (c *Client) ClustersSuspend(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/clusters/"+id+"/suspend", nil, nil)
}

func (c *Client) ClustersResume(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/clusters/"+id+"/resume", nil, nil)
}

func (c *Client) ClustersDelete(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/clusters/"+id, nil, nil)
}

func (c *Client) ClustersBoost(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/clusters/"+id+"/boost", body, nil)
}

func (c *Client) ClustersExtendBoost(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/clusters/"+id+"/extend_boost", body, nil)
}

func (c *Client) ClustersCancelBoost(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/clusters/"+id+"/cancel_boost", nil, nil)
}

func (c *Client) NetworkList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/network")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) NetworkCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/network")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) NetworkAssign(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/network/assign")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) NetworkUnassign(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/network/unassign")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) NetworkSwitch(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/network/switch")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) NetworkRelease(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/network/release")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) SendingDomainsList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/sending_domains")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) SendingDomainsGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/sending_domains/"+id, nil, nil)
}

func (c *Client) SendingDomainsCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/sending_domains")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) SendingDomainsUpdate(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPatch, "/api/v1/sending_domains/"+id, body, nil)
}

func (c *Client) SendingDomainsRefresh(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/sending_domains/"+id+"/refresh", nil, nil)
}

func (c *Client) SendingDomainsVerify(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/sending_domains/"+id+"/verify", nil, nil)
}

func (c *Client) SendingDomainsSuspend(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/sending_domains/"+id+"/suspend", nil, nil)
}

func (c *Client) SendingDomainsResume(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/sending_domains/"+id+"/resume", nil, nil)
}

func (c *Client) SendingDomainsMakePrimary(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/sending_domains/"+id+"/make_primary", nil, nil)
}

func (c *Client) SendingDomainsDelete(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/sending_domains/"+id, nil, nil)
}

func (c *Client) TenantsList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/tenants")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) TenantsGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/tenants/"+id, nil, nil)
}

func (c *Client) TenantsCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/tenants")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) TenantsDelete(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/tenants/"+id, nil, nil)
}

func (c *Client) InboxesList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/inboxes")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) InboxesGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/inboxes/"+id, nil, nil)
}

func (c *Client) InboxesCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/inboxes")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) InboxesVerify(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/inboxes/"+id+"/verify", nil, nil)
}

func (c *Client) InboxesDelete(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/inboxes/"+id, nil, nil)
}

func (c *Client) MessagesList(ctx context.Context, inboxID string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/inboxes/"+inboxID+"/inbound_messages", nil, nil)
}

func (c *Client) MessagesGet(ctx context.Context, inboxID, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/inboxes/"+inboxID+"/inbound_messages/"+id, nil, nil)
}

func (c *Client) MessagesDownloadAttachment(ctx context.Context, inboxID, id string, index int) ([]byte, error) {
	path := fmt.Sprintf("/api/v1/inboxes/%s/inbound_messages/%s/attachments/%d", inboxID, id, index)
	return c.doRaw(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) EventsList(ctx context.Context, clusterID string) (any, error) {
	path, err := c.teamsPath("/clusters/" + clusterID + "/message_events")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) EventsListTeam(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/message_events")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) EventsGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/message_events/"+id, nil, nil)
}

func (c *Client) SMTPCredentialsCreate(ctx context.Context, clusterID string, body any) (any, error) {
	path, err := c.teamsPath("/clusters/" + clusterID + "/smtp_credentials")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) SMTPCredentialsDelete(ctx context.Context, clusterID, id string) (any, error) {
	path, err := c.teamsPath("/clusters/" + clusterID + "/smtp_credentials/" + id)
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

func (c *Client) WebhooksList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/webhook_endpoints")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) WebhooksGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/webhook_endpoints/"+id, nil, nil)
}

func (c *Client) WebhooksCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/webhook_endpoints")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) WebhooksUpdate(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPatch, "/api/v1/webhook_endpoints/"+id, body, nil)
}

func (c *Client) WebhooksDelete(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/webhook_endpoints/"+id, nil, nil)
}

func (c *Client) TemplatesList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/templates")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) TemplatesGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/templates/"+id, nil, nil)
}

func (c *Client) TemplatesCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/templates")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) TemplatesUpdate(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPatch, "/api/v1/templates/"+id, body, nil)
}

func (c *Client) TemplatesPublish(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/templates/"+id+"/publish", nil, nil)
}

func (c *Client) TemplatesDuplicate(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/templates/"+id+"/duplicate", nil, nil)
}

func (c *Client) TemplatesDelete(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/templates/"+id, nil, nil)
}

func (c *Client) SuppressionsList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/suppressions")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) SuppressionsCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/suppressions")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) SuppressionsImport(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/suppressions/import")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) SuppressionsDelete(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/suppressions/"+id, nil, nil)
}

func (c *Client) FirewallGet(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/firewall")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) FirewallUpdate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/firewall")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPatch, path, body, nil)
}

func (c *Client) FirewallAddEntry(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/firewall_entries")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) FirewallDeleteEntry(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/firewall_entries/"+id, nil, nil)
}

// EmailsSendBulk sends up to 1,000 personalised messages in one request.
// Pass a cluster id to set X-Capsule-Cluster-Id. There is no Idempotency-Key:
// set "reference" in the body and check EmailsListBulk before retrying.
func (c *Client) EmailsSendBulk(ctx context.Context, body any, opts ...*SendOptions) (any, error) {
	var extra http.Header
	if len(opts) > 0 && opts[0] != nil && opts[0].ClusterID != "" {
		extra = http.Header{"X-Capsule-Cluster-Id": {opts[0].ClusterID}}
	}
	return c.do(ctx, http.MethodPost, "/api/v1/emails/bulk", body, extra)
}

// ListBulkOptions filters EmailsListBulk.
type ListBulkOptions struct {
	Reference string
}

func (c *Client) EmailsListBulk(ctx context.Context, opts *ListBulkOptions) (any, error) {
	q := url.Values{}
	if opts != nil && opts.Reference != "" {
		q.Set("reference", opts.Reference)
	}
	return c.do(ctx, http.MethodGet, withQuery("/api/v1/emails/bulk", q), nil, nil)
}

func (c *Client) EmailsGetBulk(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/emails/bulk/"+id, nil, nil)
}

func (c *Client) ClustersReactivate(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/clusters/"+id+"/reactivate", nil, nil)
}

func (c *Client) ClustersSetAutoBoost(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPatch, "/api/v1/clusters/"+id+"/auto_boost", body, nil)
}

func (c *Client) NetworkWarmup(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/network/warmup")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

// IPPoolsListOptions filters IPPoolsList.
type IPPoolsListOptions struct {
	Classification string
}

func (c *Client) IPPoolsList(ctx context.Context, opts *IPPoolsListOptions) (any, error) {
	path, err := c.teamsPath("/ip_pools")
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if opts != nil && opts.Classification != "" {
		q.Set("classification", opts.Classification)
	}
	return c.do(ctx, http.MethodGet, withQuery(path, q), nil, nil)
}

func (c *Client) IPPoolsGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/ip_pools/"+id, nil, nil)
}

func (c *Client) IPPoolsCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/ip_pools")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) IPPoolsUpdate(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPatch, "/api/v1/ip_pools/"+id, body, nil)
}

func (c *Client) IPPoolsDelete(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/ip_pools/"+id, nil, nil)
}

func (c *Client) IPPoolsAddIP(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/ip_pools/"+id+"/add_ip", body, nil)
}

func (c *Client) IPPoolsRemoveIP(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/ip_pools/"+id+"/remove_ip", body, nil)
}

func (c *Client) IPPoolsAttach(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/ip_pools/"+id+"/attach", body, nil)
}

func (c *Client) IPPoolsDetach(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/ip_pools/"+id+"/detach", body, nil)
}

func (c *Client) SendingDomainsFlushQueue(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/sending_domains/"+id+"/flush_queue", nil, nil)
}

func (c *Client) SendingDomainsMove(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/sending_domains/"+id+"/move", body, nil)
}

func (c *Client) SendingDomainsCanISendThis(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/sending_domains/"+id+"/can_i_send_this", nil, nil)
}

// SendingDomainsCanISendThisResult polls a Can I Send This report. token is required.
func (c *Client) SendingDomainsCanISendThisResult(ctx context.Context, id, token string) (any, error) {
	if token == "" {
		return nil, errors.New("token is required")
	}
	q := url.Values{"token": {token}}
	return c.do(ctx, http.MethodGet, withQuery("/api/v1/sending_domains/"+id+"/can_i_send_this", q), nil, nil)
}

func (c *Client) TenantsUpdate(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPatch, "/api/v1/tenants/"+id, body, nil)
}

func (c *Client) TenantsSuspend(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/tenants/"+id+"/suspend", nil, nil)
}

func (c *Client) TenantsResume(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/tenants/"+id+"/resume", nil, nil)
}

func (c *Client) InboxesUpdate(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPatch, "/api/v1/inboxes/"+id, body, nil)
}

// OutboundMessagesListOptions filters OutboundMessagesList. Zero values are not sent.
type OutboundMessagesListOptions struct {
	Q      string
	Before string
	Limit  int
}

func (c *Client) OutboundMessagesList(ctx context.Context, opts *OutboundMessagesListOptions) (any, error) {
	path, err := c.teamsPath("/outbound_messages")
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if opts != nil {
		if opts.Q != "" {
			q.Set("q", opts.Q)
		}
		if opts.Before != "" {
			q.Set("before", opts.Before)
		}
		if opts.Limit != 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
	}
	return c.do(ctx, http.MethodGet, withQuery(path, q), nil, nil)
}

func (c *Client) OutboundMessagesGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/outbound_messages/"+id, nil, nil)
}

// OutboundMessagesRaw returns the stored message/rfc822 source.
func (c *Client) OutboundMessagesRaw(ctx context.Context, id string) (string, error) {
	raw, err := c.doRaw(ctx, http.MethodGet, "/api/v1/outbound_messages/"+id+"/raw", nil, nil)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (c *Client) OutboundMessagesDownloadAttachment(ctx context.Context, id string, index int) ([]byte, error) {
	path := fmt.Sprintf("/api/v1/outbound_messages/%s/attachments/%d", id, index)
	return c.doRaw(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) OutboundRetentionGet(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/outbound_retention")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) OutboundRetentionUpdate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/outbound_retention")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPatch, path, body, nil)
}

func (c *Client) DKIMSigningGet(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/dkim_signing")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) DKIMSigningUpdate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/dkim_signing")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPatch, path, body, nil)
}

// RecipientsGet looks up one address. email is required.
func (c *Client) RecipientsGet(ctx context.Context, email string) (any, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}
	path, err := c.teamsPath("/recipients")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, withQuery(path, url.Values{"email": {email}}), nil, nil)
}

// AnalyticsOptions filters AnalyticsGet. Empty strings, a zero MinProcessed,
// and a nil Compare are not sent.
type AnalyticsOptions struct {
	Since        string
	Until        string
	Dimension    string
	MinProcessed int
	Compare      *bool
	CompareSince string
	CompareUntil string
}

func (c *Client) AnalyticsGet(ctx context.Context, opts *AnalyticsOptions) (any, error) {
	path, err := c.teamsPath("/analytics")
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if opts != nil {
		setString(q, "since", opts.Since)
		setString(q, "until", opts.Until)
		setString(q, "dimension", opts.Dimension)
		if opts.MinProcessed != 0 {
			q.Set("min_processed", strconv.Itoa(opts.MinProcessed))
		}
		if opts.Compare != nil {
			q.Set("compare", strconv.FormatBool(*opts.Compare))
		}
		setString(q, "compare_since", opts.CompareSince)
		setString(q, "compare_until", opts.CompareUntil)
	}
	return c.do(ctx, http.MethodGet, withQuery(path, q), nil, nil)
}

func (c *Client) StatusGet(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/status")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) PlannedSendsList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/planned_sends")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) PlannedSendsGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/planned_sends/"+id, nil, nil)
}

func (c *Client) PlannedSendsCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/planned_sends")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) PlannedSendsCancel(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/planned_sends/"+id, nil, nil)
}

// SupportTicketsListOptions filters SupportTicketsList. A nil All is not sent.
type SupportTicketsListOptions struct {
	All *bool
}

func (c *Client) SupportTicketsList(ctx context.Context, opts *SupportTicketsListOptions) (any, error) {
	path, err := c.teamsPath("/support_tickets")
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if opts != nil && opts.All != nil {
		q.Set("all", strconv.FormatBool(*opts.All))
	}
	return c.do(ctx, http.MethodGet, withQuery(path, q), nil, nil)
}

func (c *Client) SupportTicketsGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/support_tickets/"+id, nil, nil)
}

func (c *Client) SupportTicketsCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/support_tickets")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) SupportTicketsReply(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/support_tickets/"+id+"/reply", body, nil)
}

func (c *Client) SMTPCredentialsEnable(ctx context.Context, clusterID, id string) (any, error) {
	path, err := c.teamsPath("/clusters/" + clusterID + "/smtp_credentials/" + id + "/enable")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, nil, nil)
}

func (c *Client) WebhooksSendTest(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/webhook_endpoints/"+id+"/send_test", nil, nil)
}

func (c *Client) SuppressionsBulkDelete(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/suppressions/bulk_delete")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) ShieldSitesList(ctx context.Context) (any, error) {
	path, err := c.teamsPath("/shield_sites")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, path, nil, nil)
}

func (c *Client) ShieldSitesGet(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/shield_sites/"+id, nil, nil)
}

func (c *Client) ShieldSitesCreate(ctx context.Context, body any) (any, error) {
	path, err := c.teamsPath("/shield_sites")
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) ShieldSitesUpdate(ctx context.Context, id string, body any) (any, error) {
	return c.do(ctx, http.MethodPatch, "/api/v1/shield_sites/"+id, body, nil)
}

func (c *Client) ShieldSitesRotateSecret(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/shield_sites/"+id+"/rotate_secret", nil, nil)
}

func (c *Client) ShieldSitesDelete(ctx context.Context, id string) (any, error) {
	return c.do(ctx, http.MethodDelete, "/api/v1/shield_sites/"+id, nil, nil)
}

func withQuery(path string, q url.Values) string {
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}

func setString(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

// VerifyWebhook checks X-Capsule-Signature as HMAC-SHA256 of timestamp + "." + raw body.
func VerifyWebhook(secret, timestamp, signature string, body []byte) error {
	signature = strings.TrimPrefix(signature, "sha256=")
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(body)
	expected := mac.Sum(nil)
	got, err := hex.DecodeString(signature)
	if err != nil {
		return errors.New("invalid webhook signature")
	}
	if !hmac.Equal(expected, got) {
		return errors.New("invalid webhook signature")
	}
	return nil
}

func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in)+1)
	for k, v := range in {
		out[k] = v
	}
	return out
}
