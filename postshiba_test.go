package postshiba

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	teamID           = "KjkAJW"
	clusterID        = "NmQpXr"
	sendingDomainID  = "HsVtYk"
	tenantID         = "WbLcFd"
	inboxID          = "PqRzMn"
	messageID        = "GxTyVu"
	eventID          = "JkLmNp"
	smtpCredentialID = "RvWsXq"
	suppressionID    = "YtReWq"
	firewallEntryID  = "BnMkLo"
	webhookID        = "CdFgHj"
	templateID       = "TpLmQr"
)

func fixturePath(name string) string {
	return filepath.Join("..", "..", "fixtures", "catalog", name+".json")
}

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(fixturePath(name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func loadJSON(t *testing.T, name string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(loadFixture(t, name), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func asMap(t *testing.T, name string) map[string]any {
	t.Helper()
	v, ok := loadJSON(t, name).(map[string]any)
	if !ok {
		t.Fatalf("%s is not an object", name)
	}
	return v
}

func equalJSON(t *testing.T, got any, wantName string) {
	t.Helper()
	want := loadJSON(t, wantName)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func equalJSONList(t *testing.T, got any, wantName string) {
	t.Helper()
	want := []any{loadJSON(t, wantName)}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

type route struct {
	status  int
	body    []byte
	list    bool
	fixture string
}

type captured struct {
	req  *http.Request
	body []byte
}

func newMux(t *testing.T, routes map[string]route) (*httptest.Server, *captured) {
	t.Helper()
	cap := &captured{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		cap.req = r.Clone(r.Context())
		cap.body = body
		key := r.Method + " " + r.URL.Path
		rt, ok := routes[key]
		if !ok {
			t.Errorf("unexpected %s", key)
			http.NotFound(w, r)
			return
		}
		if rt.status != 0 {
			w.WriteHeader(rt.status)
		}
		if rt.body != nil {
			_, _ = w.Write(rt.body)
			return
		}
		if rt.fixture == "" {
			return
		}
		data := loadFixture(t, rt.fixture)
		if rt.list {
			data = append(append([]byte("["), data...), ']')
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv, cap
}

func clientFor(srv *httptest.Server) *Client {
	return NewClient("test-key", WithBaseURL(srv.URL), WithTeamID(teamID))
}

func TestBearerAndBaseURL(t *testing.T) {
	var gotAuth, gotHost string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotHost = r.Host
		_, _ = w.Write(loadFixture(t, "whoami"))
	}))
	t.Cleanup(srv.Close)

	c := NewClient("test-key", WithBaseURL(srv.URL))
	if _, err := c.UsersMe(context.Background()); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer test-key" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if !strings.Contains(srv.URL, gotHost) {
		t.Fatalf("host %q not in %s", gotHost, srv.URL)
	}
}

func TestEmailsSend(t *testing.T) {
	srv, cap := newMux(t, map[string]route{
		"POST /api/v1/emails": {fixture: "email_send_response"},
	})
	c := clientFor(srv)
	got, err := c.EmailsSend(context.Background(), asMap(t, "email_send_request"), nil)
	if err != nil {
		t.Fatal(err)
	}
	equalJSON(t, got, "email_send_response")
	var sent any
	if err := json.Unmarshal(cap.body, &sent); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sent, loadJSON(t, "email_send_request")) {
		t.Fatalf("body = %#v", sent)
	}
	if cap.req.Header.Get("X-Capsule-Cluster-Id") != "" {
		t.Fatalf("X-Capsule-Cluster-Id = %q", cap.req.Header.Get("X-Capsule-Cluster-Id"))
	}
}

func TestEmailsSendTemplate(t *testing.T) {
	srv, cap := newMux(t, map[string]route{
		"POST /api/v1/emails": {fixture: "email_send_template_response"},
	})
	c := clientFor(srv)
	got, err := c.EmailsSend(context.Background(), asMap(t, "email_send_template_request"), nil)
	if err != nil {
		t.Fatal(err)
	}
	equalJSON(t, got, "email_send_template_response")
	var sent any
	if err := json.Unmarshal(cap.body, &sent); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sent, loadJSON(t, "email_send_template_request")) {
		t.Fatalf("body = %#v", sent)
	}
}

func TestEmailsSendPinsCluster(t *testing.T) {
	srv, cap := newMux(t, map[string]route{
		"POST /api/v1/emails": {fixture: "email_send_response"},
	})
	c := clientFor(srv)
	got, err := c.EmailsSend(context.Background(), asMap(t, "email_send_request"), &SendOptions{ClusterID: clusterID})
	if err != nil {
		t.Fatal(err)
	}
	equalJSON(t, got, "email_send_response")
	if cap.req.URL.Path != "/api/v1/emails" {
		t.Fatalf("path = %s", cap.req.URL.Path)
	}
	if cap.req.Header.Get("X-Capsule-Cluster-Id") != clusterID {
		t.Fatalf("X-Capsule-Cluster-Id = %q", cap.req.Header.Get("X-Capsule-Cluster-Id"))
	}
}

func TestEmailsSendOnClusterIdempotencyAndSandbox(t *testing.T) {
	var gotKey string
	var sent map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/teams/KjkAJW/clusters/NmQpXr/sends" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		gotKey = r.Header.Get("Idempotency-Key")
		if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(loadFixture(t, "email_sandbox_response"))
	}))
	t.Cleanup(srv.Close)

	body := asMap(t, "email_send_request")
	c := clientFor(srv)
	got, err := c.EmailsSendOnCluster(context.Background(), clusterID, body, &SendOnClusterOptions{
		IdempotencyKey: "idem-1",
		Sandbox:        true,
	})
	if err != nil {
		t.Fatal(err)
	}
	equalJSON(t, got, "email_sandbox_response")
	if gotKey != "idem-1" {
		t.Fatalf("Idempotency-Key = %q", gotKey)
	}
	if sent["sandbox"] != true {
		t.Fatalf("sandbox = %#v", sent["sandbox"])
	}
	if _, ok := body["sandbox"]; ok {
		t.Fatal("caller body was mutated")
	}
	queued, _ := got.(map[string]any)["queued"].(bool)
	if queued {
		t.Fatal("sandbox response queued should be false")
	}
}

func TestEveryMethod(t *testing.T) {
	ctx := context.Background()
	routes := map[string]route{
		"GET /api/v1/users/me":                                                {fixture: "whoami"},
		"POST /api/v1/emails":                                                 {fixture: "email_send_response"},
		"POST /api/v1/teams/KjkAJW/clusters/NmQpXr/sends":                     {fixture: "email_sandbox_response"},
		"GET /api/v1/teams/KjkAJW/clusters":                                   {fixture: "cluster", list: true},
		"GET /api/v1/clusters/NmQpXr":                                         {fixture: "cluster"},
		"POST /api/v1/teams/KjkAJW/clusters":                                  {fixture: "cluster"},
		"PATCH /api/v1/clusters/NmQpXr":                                       {fixture: "cluster_updated"},
		"POST /api/v1/clusters/NmQpXr/suspend":                                {fixture: "cluster_suspended"},
		"POST /api/v1/clusters/NmQpXr/resume":                                 {fixture: "cluster"},
		"DELETE /api/v1/clusters/NmQpXr":                                      {fixture: "cluster_deprovisioned"},
		"POST /api/v1/clusters/NmQpXr/boost":                                  {fixture: "cluster_boosted"},
		"POST /api/v1/clusters/NmQpXr/extend_boost":                           {fixture: "cluster_boosted"},
		"POST /api/v1/clusters/NmQpXr/cancel_boost":                           {fixture: "cluster"},
		"GET /api/v1/teams/KjkAJW/network":                                    {fixture: "network", list: true},
		"POST /api/v1/teams/KjkAJW/network":                                   {fixture: "network_assigned"},
		"POST /api/v1/teams/KjkAJW/network/assign":                            {fixture: "network_dedicated"},
		"POST /api/v1/teams/KjkAJW/network/unassign":                          {fixture: "network"},
		"POST /api/v1/teams/KjkAJW/network/switch":                            {fixture: "network_assigned"},
		"POST /api/v1/teams/KjkAJW/network/release":                           {fixture: "network_released"},
		"GET /api/v1/teams/KjkAJW/sending_domains":                            {fixture: "sending_domain", list: true},
		"GET /api/v1/sending_domains/HsVtYk":                                  {fixture: "sending_domain"},
		"POST /api/v1/teams/KjkAJW/sending_domains":                           {fixture: "sending_domain"},
		"PATCH /api/v1/sending_domains/HsVtYk":                                {fixture: "sending_domain_updated"},
		"POST /api/v1/sending_domains/HsVtYk/refresh":                         {fixture: "sending_domain"},
		"POST /api/v1/sending_domains/HsVtYk/verify":                          {fixture: "sending_domain"},
		"POST /api/v1/sending_domains/HsVtYk/suspend":                         {fixture: "sending_domain_suspended"},
		"POST /api/v1/sending_domains/HsVtYk/resume":                          {fixture: "sending_domain"},
		"POST /api/v1/sending_domains/HsVtYk/make_primary":                    {fixture: "sending_domain_primary"},
		"DELETE /api/v1/sending_domains/HsVtYk":                               {fixture: "empty"},
		"GET /api/v1/teams/KjkAJW/tenants":                                    {fixture: "tenant", list: true},
		"GET /api/v1/tenants/WbLcFd":                                          {fixture: "tenant"},
		"POST /api/v1/teams/KjkAJW/tenants":                                   {fixture: "tenant"},
		"DELETE /api/v1/tenants/WbLcFd":                                       {fixture: "empty"},
		"GET /api/v1/teams/KjkAJW/inboxes":                                    {fixture: "inbox_index", list: true},
		"GET /api/v1/inboxes/PqRzMn":                                          {fixture: "inbox"},
		"POST /api/v1/teams/KjkAJW/inboxes":                                   {fixture: "inbox"},
		"POST /api/v1/inboxes/PqRzMn/verify":                                  {fixture: "inbox_index"},
		"DELETE /api/v1/inboxes/PqRzMn":                                       {fixture: "inbox_index"},
		"GET /api/v1/inboxes/PqRzMn/inbound_messages":                         {fixture: "message", list: true},
		"GET /api/v1/inboxes/PqRzMn/inbound_messages/GxTyVu":                  {fixture: "message_show"},
		"GET /api/v1/inboxes/PqRzMn/inbound_messages/GxTyVu/attachments/1":    {body: []byte("png")},
		"GET /api/v1/teams/KjkAJW/clusters/NmQpXr/message_events":             {fixture: "event", list: true},
		"GET /api/v1/teams/KjkAJW/message_events":                             {fixture: "event", list: true},
		"GET /api/v1/message_events/JkLmNp":                                   {fixture: "event"},
		"GET /api/v1/teams/KjkAJW/templates":                                  {fixture: "template", list: true},
		"GET /api/v1/templates/TpLmQr":                                        {fixture: "template"},
		"POST /api/v1/teams/KjkAJW/templates":                                 {fixture: "template"},
		"PATCH /api/v1/templates/TpLmQr":                                      {fixture: "template_updated"},
		"POST /api/v1/templates/TpLmQr/publish":                               {fixture: "template"},
		"POST /api/v1/templates/TpLmQr/duplicate":                             {fixture: "template_duplicated"},
		"DELETE /api/v1/templates/TpLmQr":                                     {fixture: "empty"},
		"POST /api/v1/teams/KjkAJW/clusters/NmQpXr/smtp_credentials":          {fixture: "smtp_credential_create"},
		"DELETE /api/v1/teams/KjkAJW/clusters/NmQpXr/smtp_credentials/RvWsXq": {fixture: "smtp_credential_deleted"},
		"GET /api/v1/teams/KjkAJW/webhook_endpoints":                          {fixture: "webhook", list: true},
		"GET /api/v1/webhook_endpoints/CdFgHj":                                {fixture: "webhook_show"},
		"POST /api/v1/teams/KjkAJW/webhook_endpoints":                         {fixture: "webhook_show"},
		"PATCH /api/v1/webhook_endpoints/CdFgHj":                              {fixture: "webhook"},
		"DELETE /api/v1/webhook_endpoints/CdFgHj":                             {fixture: "empty"},
		"GET /api/v1/teams/KjkAJW/suppressions":                               {fixture: "suppression", list: true},
		"POST /api/v1/teams/KjkAJW/suppressions":                              {fixture: "suppression"},
		"POST /api/v1/teams/KjkAJW/suppressions/import":                       {fixture: "suppression_import"},
		"DELETE /api/v1/suppressions/YtReWq":                                  {fixture: "empty"},
		"GET /api/v1/teams/KjkAJW/firewall":                                   {fixture: "firewall"},
		"PATCH /api/v1/teams/KjkAJW/firewall":                                 {fixture: "firewall"},
		"POST /api/v1/teams/KjkAJW/firewall_entries":                          {fixture: "firewall_entry"},
		"DELETE /api/v1/firewall_entries/BnMkLo":                              {fixture: "empty"},
	}
	srv, cap := newMux(t, routes)
	c := clientFor(srv)

	cases := []struct {
		name string
		call func() (any, error)
		want string
		list bool
	}{
		{"users.me", func() (any, error) { return c.UsersMe(ctx) }, "whoami", false},
		{"emails.send", func() (any, error) { return c.EmailsSend(ctx, asMap(t, "email_send_request"), nil) }, "email_send_response", false},
		{"emails.sendOnCluster", func() (any, error) {
			return c.EmailsSendOnCluster(ctx, clusterID, asMap(t, "email_send_request"), nil)
		}, "email_sandbox_response", false},
		{"clusters.list", func() (any, error) { return c.ClustersList(ctx) }, "cluster", true},
		{"clusters.get", func() (any, error) { return c.ClustersGet(ctx, clusterID) }, "cluster", false},
		{"clusters.create", func() (any, error) { return c.ClustersCreate(ctx, asMap(t, "cluster_create_request")) }, "cluster", false},
		{"clusters.update", func() (any, error) {
			return c.ClustersUpdate(ctx, clusterID, asMap(t, "cluster_update_request"))
		}, "cluster_updated", false},
		{"clusters.suspend", func() (any, error) { return c.ClustersSuspend(ctx, clusterID) }, "cluster_suspended", false},
		{"clusters.resume", func() (any, error) { return c.ClustersResume(ctx, clusterID) }, "cluster", false},
		{"clusters.delete", func() (any, error) { return c.ClustersDelete(ctx, clusterID) }, "cluster_deprovisioned", false},
		{"clusters.boost", func() (any, error) {
			return c.ClustersBoost(ctx, clusterID, asMap(t, "cluster_boost_request"))
		}, "cluster_boosted", false},
		{"clusters.extendBoost", func() (any, error) {
			return c.ClustersExtendBoost(ctx, clusterID, asMap(t, "cluster_extend_boost_request"))
		}, "cluster_boosted", false},
		{"clusters.cancelBoost", func() (any, error) { return c.ClustersCancelBoost(ctx, clusterID) }, "cluster", false},
		{"network.list", func() (any, error) { return c.NetworkList(ctx) }, "network", true},
		{"network.create", func() (any, error) {
			return c.NetworkCreate(ctx, asMap(t, "network_create_request"))
		}, "network_assigned", false},
		{"network.assign", func() (any, error) {
			return c.NetworkAssign(ctx, asMap(t, "network_create_request"))
		}, "network_dedicated", false},
		{"network.unassign", func() (any, error) {
			return c.NetworkUnassign(ctx, asMap(t, "network_create_request"))
		}, "network", false},
		{"network.switch", func() (any, error) {
			return c.NetworkSwitch(ctx, asMap(t, "network_create_request"))
		}, "network_assigned", false},
		{"network.release", func() (any, error) {
			return c.NetworkRelease(ctx, asMap(t, "network_release_request"))
		}, "network_released", false},
		{"sendingDomains.list", func() (any, error) { return c.SendingDomainsList(ctx) }, "sending_domain", true},
		{"sendingDomains.get", func() (any, error) { return c.SendingDomainsGet(ctx, sendingDomainID) }, "sending_domain", false},
		{"sendingDomains.create", func() (any, error) {
			return c.SendingDomainsCreate(ctx, asMap(t, "sending_domain_create_request"))
		}, "sending_domain", false},
		{"sendingDomains.update", func() (any, error) {
			return c.SendingDomainsUpdate(ctx, sendingDomainID, asMap(t, "sending_domain_update_request"))
		}, "sending_domain_updated", false},
		{"sendingDomains.refresh", func() (any, error) {
			return c.SendingDomainsRefresh(ctx, sendingDomainID)
		}, "sending_domain", false},
		{"sendingDomains.verify", func() (any, error) { return c.SendingDomainsVerify(ctx, sendingDomainID) }, "sending_domain", false},
		{"sendingDomains.suspend", func() (any, error) {
			return c.SendingDomainsSuspend(ctx, sendingDomainID)
		}, "sending_domain_suspended", false},
		{"sendingDomains.resume", func() (any, error) { return c.SendingDomainsResume(ctx, sendingDomainID) }, "sending_domain", false},
		{"sendingDomains.makePrimary", func() (any, error) {
			return c.SendingDomainsMakePrimary(ctx, sendingDomainID)
		}, "sending_domain_primary", false},
		{"sendingDomains.delete", func() (any, error) { return c.SendingDomainsDelete(ctx, sendingDomainID) }, "empty", false},
		{"tenants.list", func() (any, error) { return c.TenantsList(ctx) }, "tenant", true},
		{"tenants.get", func() (any, error) { return c.TenantsGet(ctx, tenantID) }, "tenant", false},
		{"tenants.create", func() (any, error) { return c.TenantsCreate(ctx, asMap(t, "tenant_create_request")) }, "tenant", false},
		{"tenants.delete", func() (any, error) { return c.TenantsDelete(ctx, tenantID) }, "empty", false},
		{"inboxes.list", func() (any, error) { return c.InboxesList(ctx) }, "inbox_index", true},
		{"inboxes.get", func() (any, error) { return c.InboxesGet(ctx, inboxID) }, "inbox", false},
		{"inboxes.create", func() (any, error) { return c.InboxesCreate(ctx, asMap(t, "inbox_create_request")) }, "inbox", false},
		{"inboxes.verify", func() (any, error) { return c.InboxesVerify(ctx, inboxID) }, "inbox_index", false},
		{"inboxes.delete", func() (any, error) { return c.InboxesDelete(ctx, inboxID) }, "inbox_index", false},
		{"messages.list", func() (any, error) { return c.MessagesList(ctx, inboxID) }, "message", true},
		{"messages.get", func() (any, error) { return c.MessagesGet(ctx, inboxID, messageID) }, "message_show", false},
		{"events.list", func() (any, error) { return c.EventsList(ctx, clusterID) }, "event", true},
		{"events.listTeam", func() (any, error) { return c.EventsListTeam(ctx) }, "event", true},
		{"events.get", func() (any, error) { return c.EventsGet(ctx, eventID) }, "event", false},
		{"templates.list", func() (any, error) { return c.TemplatesList(ctx) }, "template", true},
		{"templates.get", func() (any, error) { return c.TemplatesGet(ctx, templateID) }, "template", false},
		{"templates.create", func() (any, error) {
			return c.TemplatesCreate(ctx, asMap(t, "template_create_request"))
		}, "template", false},
		{"templates.update", func() (any, error) {
			return c.TemplatesUpdate(ctx, templateID, asMap(t, "template_update_request"))
		}, "template_updated", false},
		{"templates.publish", func() (any, error) { return c.TemplatesPublish(ctx, templateID) }, "template", false},
		{"templates.duplicate", func() (any, error) { return c.TemplatesDuplicate(ctx, templateID) }, "template_duplicated", false},
		{"templates.delete", func() (any, error) { return c.TemplatesDelete(ctx, templateID) }, "empty", false},
		{"smtpCredentials.create", func() (any, error) {
			return c.SMTPCredentialsCreate(ctx, clusterID, asMap(t, "smtp_credential_create_request"))
		}, "smtp_credential_create", false},
		{"smtpCredentials.delete", func() (any, error) {
			return c.SMTPCredentialsDelete(ctx, clusterID, smtpCredentialID)
		}, "smtp_credential_deleted", false},
		{"webhooks.list", func() (any, error) { return c.WebhooksList(ctx) }, "webhook", true},
		{"webhooks.get", func() (any, error) { return c.WebhooksGet(ctx, webhookID) }, "webhook_show", false},
		{"webhooks.create", func() (any, error) {
			return c.WebhooksCreate(ctx, asMap(t, "webhook_create_request"))
		}, "webhook_show", false},
		{"webhooks.update", func() (any, error) {
			return c.WebhooksUpdate(ctx, webhookID, asMap(t, "webhook_update_request"))
		}, "webhook", false},
		{"webhooks.delete", func() (any, error) { return c.WebhooksDelete(ctx, webhookID) }, "empty", false},
		{"suppressions.list", func() (any, error) { return c.SuppressionsList(ctx) }, "suppression", true},
		{"suppressions.create", func() (any, error) {
			return c.SuppressionsCreate(ctx, asMap(t, "suppression_create_request"))
		}, "suppression", false},
		{"suppressions.import", func() (any, error) {
			return c.SuppressionsImport(ctx, asMap(t, "suppression_import_request"))
		}, "suppression_import", false},
		{"suppressions.delete", func() (any, error) { return c.SuppressionsDelete(ctx, suppressionID) }, "empty", false},
		{"firewall.get", func() (any, error) { return c.FirewallGet(ctx) }, "firewall", false},
		{"firewall.update", func() (any, error) {
			return c.FirewallUpdate(ctx, asMap(t, "firewall_update_request"))
		}, "firewall", false},
		{"firewall.addEntry", func() (any, error) {
			return c.FirewallAddEntry(ctx, asMap(t, "firewall_entry_create_request"))
		}, "firewall_entry", false},
		{"firewall.deleteEntry", func() (any, error) { return c.FirewallDeleteEntry(ctx, firewallEntryID) }, "empty", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.call()
			if err != nil {
				t.Fatal(err)
			}
			if tc.list {
				equalJSONList(t, got, tc.want)
				return
			}
			equalJSON(t, got, tc.want)
		})
	}

	raw, err := c.MessagesDownloadAttachment(ctx, inboxID, messageID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "png" {
		t.Fatalf("attachment = %q", raw)
	}
	if cap.req.URL.Path != "/api/v1/inboxes/PqRzMn/inbound_messages/GxTyVu/attachments/1" {
		t.Fatalf("attachment path = %s", cap.req.URL.Path)
	}
}

func TestAPIErrors(t *testing.T) {
	cases := []struct {
		status  int
		fixture string
		code    string
		field   string
	}{
		{403, "error_403", "cluster_not_ready", "cluster"},
		{422, "error_422", "invalid", "from"},
	}
	for _, tc := range cases {
		t.Run(tc.fixture, func(t *testing.T) {
			srv, _ := newMux(t, map[string]route{
				"GET /api/v1/teams/KjkAJW/clusters": {status: tc.status, fixture: tc.fixture},
			})
			_, err := clientFor(srv).ClustersList(context.Background())
			var apiErr *Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v", err)
			}
			if apiErr.Err != tc.code || apiErr.Field != tc.field {
				t.Fatalf("%+v", apiErr)
			}
			if apiErr.Message == "" {
				t.Fatal("missing message")
			}
		})
	}
}

func TestVerifyWebhook(t *testing.T) {
	fix := asMap(t, "webhook_verify")
	secret := fix["secret"].(string)
	timestamp := fix["timestamp"].(string)
	body := []byte(fix["body"].(string))
	signature := fix["signature"].(string)

	if err := VerifyWebhook(secret, timestamp, signature, body); err != nil {
		t.Fatal(err)
	}
	if err := VerifyWebhook(secret, timestamp, strings.TrimPrefix(signature, "sha256="), body); err != nil {
		t.Fatal(err)
	}
	if err := VerifyWebhook(secret, timestamp, signature, []byte("nope")); err == nil {
		t.Fatal("expected reject")
	}
}

func TestSMTPPasswordCreateAndDelete(t *testing.T) {
	ctx := context.Background()
	srv, _ := newMux(t, map[string]route{
		"POST /api/v1/teams/KjkAJW/clusters/NmQpXr/smtp_credentials":          {fixture: "smtp_credential_create"},
		"DELETE /api/v1/teams/KjkAJW/clusters/NmQpXr/smtp_credentials/RvWsXq": {fixture: "smtp_credential_deleted"},
	})
	c := clientFor(srv)
	created, err := c.SMTPCredentialsCreate(ctx, clusterID, asMap(t, "smtp_credential_create_request"))
	if err != nil {
		t.Fatal(err)
	}
	if created.(map[string]any)["password"] != "once-only-password" {
		t.Fatalf("create password = %#v", created)
	}
	deleted, err := c.SMTPCredentialsDelete(ctx, clusterID, smtpCredentialID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := deleted.(map[string]any)["password"]; ok {
		t.Fatal("delete leaked password")
	}
}

func TestWebhookSecretListGetCreate(t *testing.T) {
	ctx := context.Background()
	srv, _ := newMux(t, map[string]route{
		"GET /api/v1/teams/KjkAJW/webhook_endpoints":  {fixture: "webhook", list: true},
		"GET /api/v1/webhook_endpoints/CdFgHj":        {fixture: "webhook_show"},
		"POST /api/v1/teams/KjkAJW/webhook_endpoints": {fixture: "webhook_show"},
		"PATCH /api/v1/webhook_endpoints/CdFgHj":      {fixture: "webhook"},
	})
	c := clientFor(srv)
	list, err := c.WebhooksList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	items := list.([]any)
	if _, ok := items[0].(map[string]any)["secret"]; ok {
		t.Fatal("list leaked secret")
	}
	show, err := c.WebhooksGet(ctx, webhookID)
	if err != nil {
		t.Fatal(err)
	}
	if show.(map[string]any)["secret"] != "hex-secret" {
		t.Fatalf("get secret = %#v", show)
	}
	created, err := c.WebhooksCreate(ctx, asMap(t, "webhook_create_request"))
	if err != nil {
		t.Fatal(err)
	}
	if created.(map[string]any)["secret"] != "hex-secret" {
		t.Fatalf("create secret = %#v", created)
	}
	updated, err := c.WebhooksUpdate(ctx, webhookID, asMap(t, "webhook_update_request"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := updated.(map[string]any)["secret"]; ok {
		t.Fatal("update leaked secret")
	}
	equalJSON(t, updated, "webhook")
}

func TestMissingTeamID(t *testing.T) {
	c := NewClient("test-key", WithBaseURL("http://127.0.0.1:1"))
	_, err := c.ClustersList(context.Background())
	if err == nil || !strings.Contains(err.Error(), "team id") {
		t.Fatalf("err = %v", err)
	}
}

func TestDefaultBaseURL(t *testing.T) {
	c := NewClient("key")
	if c.baseURL != "https://app.postshiba.com" {
		t.Fatalf("baseURL = %q", c.baseURL)
	}
}

const (
	ipPoolID          = "PoOlIp"
	outboundMessageID = "OuTbMs"
	plannedSendID     = "PlAnSd"
	supportTicketID   = "SuPtKt"
	shieldSiteID      = "ShLdSt"
	bulkSendID        = "bLkSnD"
)

type catalogRequest struct {
	method string
	path   string
	query  string
	header http.Header
	body   []byte
}

// newCatalogServer serves one response per request and records every request.
func newCatalogServer(t *testing.T) (*Client, *[]catalogRequest, *[]byte) {
	t.Helper()
	var reqs []catalogRequest
	var respond []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		reqs = append(reqs, catalogRequest{
			method: r.Method,
			path:   r.URL.Path,
			query:  r.URL.RawQuery,
			header: r.Header.Clone(),
			body:   body,
		})
		_, _ = w.Write(respond)
	}))
	t.Cleanup(srv.Close)
	return clientFor(srv), &reqs, &respond
}

func boolPtr(b bool) *bool { return &b }

func TestCatalogOperations(t *testing.T) {
	ctx := context.Background()
	c, reqs, respond := newCatalogServer(t)

	cases := []struct {
		name     string
		call     func() (any, error)
		method   string
		path     string
		query    string
		request  string
		response string
	}{
		{"emails.sendBulk", func() (any, error) {
			return c.EmailsSendBulk(ctx, asMap(t, "bulk_send_request"))
		}, "POST", "/api/v1/emails/bulk", "", "bulk_send_request", "bulk_send_accepted"},
		{"emails.listBulk", func() (any, error) {
			return c.EmailsListBulk(ctx, &ListBulkOptions{Reference: "invites-2026-11-28"})
		}, "GET", "/api/v1/emails/bulk", "reference=invites-2026-11-28", "", "bulk_send_list"},
		{"emails.getBulk", func() (any, error) { return c.EmailsGetBulk(ctx, bulkSendID) },
			"GET", "/api/v1/emails/bulk/bLkSnD", "", "", "bulk_send"},
		{"clusters.reactivate", func() (any, error) { return c.ClustersReactivate(ctx, clusterID) },
			"POST", "/api/v1/clusters/NmQpXr/reactivate", "", "", "cluster_reactivated"},
		{"clusters.setAutoBoost", func() (any, error) {
			return c.ClustersSetAutoBoost(ctx, clusterID, asMap(t, "cluster_auto_boost_request"))
		}, "PATCH", "/api/v1/clusters/NmQpXr/auto_boost", "", "cluster_auto_boost_request", "cluster_auto_boost"},
		{"network.warmup", func() (any, error) {
			return c.NetworkWarmup(ctx, asMap(t, "network_warmup_request"))
		}, "POST", "/api/v1/teams/KjkAJW/network/warmup", "", "network_warmup_request", "network_warmup"},
		{"ipPools.list", func() (any, error) {
			return c.IPPoolsList(ctx, &IPPoolsListOptions{Classification: "bulk"})
		}, "GET", "/api/v1/teams/KjkAJW/ip_pools", "classification=bulk", "", "ip_pool_list"},
		{"ipPools.get", func() (any, error) { return c.IPPoolsGet(ctx, ipPoolID) },
			"GET", "/api/v1/ip_pools/PoOlIp", "", "", "ip_pool"},
		{"ipPools.create", func() (any, error) {
			return c.IPPoolsCreate(ctx, asMap(t, "ip_pool_create_request"))
		}, "POST", "/api/v1/teams/KjkAJW/ip_pools", "", "ip_pool_create_request", "ip_pool_created"},
		{"ipPools.update", func() (any, error) {
			return c.IPPoolsUpdate(ctx, ipPoolID, asMap(t, "ip_pool_update_request"))
		}, "PATCH", "/api/v1/ip_pools/PoOlIp", "", "ip_pool_update_request", "ip_pool_updated"},
		{"ipPools.delete", func() (any, error) { return c.IPPoolsDelete(ctx, ipPoolID) },
			"DELETE", "/api/v1/ip_pools/PoOlIp", "", "", "ip_pool_deleted"},
		{"ipPools.addIp", func() (any, error) {
			return c.IPPoolsAddIP(ctx, ipPoolID, asMap(t, "ip_pool_add_ip_request"))
		}, "POST", "/api/v1/ip_pools/PoOlIp/add_ip", "", "ip_pool_add_ip_request", "ip_pool_ip_added"},
		{"ipPools.removeIp", func() (any, error) {
			return c.IPPoolsRemoveIP(ctx, ipPoolID, asMap(t, "ip_pool_remove_ip_request"))
		}, "POST", "/api/v1/ip_pools/PoOlIp/remove_ip", "", "ip_pool_remove_ip_request", "ip_pool_ip_removed"},
		{"ipPools.attach", func() (any, error) {
			return c.IPPoolsAttach(ctx, ipPoolID, asMap(t, "ip_pool_attach_request"))
		}, "POST", "/api/v1/ip_pools/PoOlIp/attach", "", "ip_pool_attach_request", "ip_pool_attached"},
		{"ipPools.detach", func() (any, error) {
			return c.IPPoolsDetach(ctx, ipPoolID, asMap(t, "ip_pool_attach_request"))
		}, "POST", "/api/v1/ip_pools/PoOlIp/detach", "", "ip_pool_attach_request", "ip_pool_detached"},
		{"sendingDomains.flushQueue", func() (any, error) { return c.SendingDomainsFlushQueue(ctx, sendingDomainID) },
			"POST", "/api/v1/sending_domains/HsVtYk/flush_queue", "", "", "sending_domain_flushed"},
		{"sendingDomains.move", func() (any, error) {
			return c.SendingDomainsMove(ctx, sendingDomainID, asMap(t, "sending_domain_move_request"))
		}, "POST", "/api/v1/sending_domains/HsVtYk/move", "", "sending_domain_move_request", "sending_domain_moved"},
		{"sendingDomains.canISendThis", func() (any, error) { return c.SendingDomainsCanISendThis(ctx, sendingDomainID) },
			"POST", "/api/v1/sending_domains/HsVtYk/can_i_send_this", "", "", "can_i_send_this_started"},
		{"sendingDomains.canISendThisResult", func() (any, error) {
			return c.SendingDomainsCanISendThisResult(ctx, sendingDomainID, "tok_cist")
		}, "GET", "/api/v1/sending_domains/HsVtYk/can_i_send_this", "token=tok_cist", "", "can_i_send_this_ready"},
		{"tenants.update", func() (any, error) {
			return c.TenantsUpdate(ctx, tenantID, asMap(t, "tenant_update_request"))
		}, "PATCH", "/api/v1/tenants/WbLcFd", "", "tenant_update_request", "tenant_updated"},
		{"tenants.suspend", func() (any, error) { return c.TenantsSuspend(ctx, tenantID) },
			"POST", "/api/v1/tenants/WbLcFd/suspend", "", "", "tenant_suspended"},
		{"tenants.resume", func() (any, error) { return c.TenantsResume(ctx, tenantID) },
			"POST", "/api/v1/tenants/WbLcFd/resume", "", "", "tenant_resumed"},
		{"inboxes.update", func() (any, error) {
			return c.InboxesUpdate(ctx, inboxID, asMap(t, "inbox_update_request"))
		}, "PATCH", "/api/v1/inboxes/PqRzMn", "", "inbox_update_request", "inbox_updated"},
		{"outboundMessages.list", func() (any, error) {
			return c.OutboundMessagesList(ctx, &OutboundMessagesListOptions{Q: "receipt", Before: "OuTbMs", Limit: 25})
		}, "GET", "/api/v1/teams/KjkAJW/outbound_messages", "before=OuTbMs&limit=25&q=receipt", "", "outbound_message_list"},
		{"outboundMessages.get", func() (any, error) { return c.OutboundMessagesGet(ctx, outboundMessageID) },
			"GET", "/api/v1/outbound_messages/OuTbMs", "", "", "outbound_message"},
		{"outboundRetention.get", func() (any, error) { return c.OutboundRetentionGet(ctx) },
			"GET", "/api/v1/teams/KjkAJW/outbound_retention", "", "", "outbound_retention"},
		{"outboundRetention.update", func() (any, error) {
			return c.OutboundRetentionUpdate(ctx, asMap(t, "outbound_retention_update_request"))
		}, "PATCH", "/api/v1/teams/KjkAJW/outbound_retention", "", "outbound_retention_update_request", "outbound_retention_updated"},
		{"dkimSigning.get", func() (any, error) { return c.DKIMSigningGet(ctx) },
			"GET", "/api/v1/teams/KjkAJW/dkim_signing", "", "", "dkim_signing"},
		{"dkimSigning.update", func() (any, error) {
			return c.DKIMSigningUpdate(ctx, asMap(t, "dkim_signing_update_request"))
		}, "PATCH", "/api/v1/teams/KjkAJW/dkim_signing", "", "dkim_signing_update_request", "dkim_signing_updated"},
		{"recipients.get", func() (any, error) { return c.RecipientsGet(ctx, "dest@example.com") },
			"GET", "/api/v1/teams/KjkAJW/recipients", "email=dest%40example.com", "", "recipient"},
		{"analytics.get", func() (any, error) {
			return c.AnalyticsGet(ctx, &AnalyticsOptions{
				Since:        "2026-09-15T12:00:00Z",
				Until:        "2026-09-16T12:00:00Z",
				Dimension:    "mx_provider",
				MinProcessed: 5,
				Compare:      boolPtr(false),
				CompareSince: "2026-09-14T12:00:00Z",
				CompareUntil: "2026-09-15T12:00:00Z",
			})
		}, "GET", "/api/v1/teams/KjkAJW/analytics",
			"compare=false&compare_since=2026-09-14T12%3A00%3A00Z&compare_until=2026-09-15T12%3A00%3A00Z&dimension=mx_provider&min_processed=5&since=2026-09-15T12%3A00%3A00Z&until=2026-09-16T12%3A00%3A00Z",
			"", "analytics"},
		{"status.get", func() (any, error) { return c.StatusGet(ctx) },
			"GET", "/api/v1/teams/KjkAJW/status", "", "", "status"},
		{"plannedSends.list", func() (any, error) { return c.PlannedSendsList(ctx) },
			"GET", "/api/v1/teams/KjkAJW/planned_sends", "", "", "planned_send_list"},
		{"plannedSends.get", func() (any, error) { return c.PlannedSendsGet(ctx, plannedSendID) },
			"GET", "/api/v1/planned_sends/PlAnSd", "", "", "planned_send"},
		{"plannedSends.create", func() (any, error) {
			return c.PlannedSendsCreate(ctx, asMap(t, "planned_send_create_request"))
		}, "POST", "/api/v1/teams/KjkAJW/planned_sends", "", "planned_send_create_request", "planned_send_created"},
		{"plannedSends.cancel", func() (any, error) { return c.PlannedSendsCancel(ctx, plannedSendID) },
			"DELETE", "/api/v1/planned_sends/PlAnSd", "", "", "planned_send_cancelled"},
		{"supportTickets.list", func() (any, error) {
			return c.SupportTicketsList(ctx, &SupportTicketsListOptions{All: boolPtr(true)})
		}, "GET", "/api/v1/teams/KjkAJW/support_tickets", "all=true", "", "support_ticket_list"},
		{"supportTickets.get", func() (any, error) { return c.SupportTicketsGet(ctx, supportTicketID) },
			"GET", "/api/v1/support_tickets/SuPtKt", "", "", "support_ticket"},
		{"supportTickets.create", func() (any, error) {
			return c.SupportTicketsCreate(ctx, asMap(t, "support_ticket_create_request"))
		}, "POST", "/api/v1/teams/KjkAJW/support_tickets", "", "support_ticket_create_request", "support_ticket_created"},
		{"supportTickets.reply", func() (any, error) {
			return c.SupportTicketsReply(ctx, supportTicketID, asMap(t, "support_ticket_reply_request"))
		}, "POST", "/api/v1/support_tickets/SuPtKt/reply", "", "support_ticket_reply_request", "support_ticket_replied"},
		{"smtpCredentials.enable", func() (any, error) {
			return c.SMTPCredentialsEnable(ctx, clusterID, smtpCredentialID)
		}, "POST", "/api/v1/teams/KjkAJW/clusters/NmQpXr/smtp_credentials/RvWsXq/enable", "", "", "smtp_credential_enabled"},
		{"webhooks.sendTest", func() (any, error) { return c.WebhooksSendTest(ctx, webhookID) },
			"POST", "/api/v1/webhook_endpoints/CdFgHj/send_test", "", "", "webhook_send_test"},
		{"suppressions.bulkDelete", func() (any, error) {
			return c.SuppressionsBulkDelete(ctx, asMap(t, "suppression_bulk_delete_request"))
		}, "POST", "/api/v1/teams/KjkAJW/suppressions/bulk_delete", "", "suppression_bulk_delete_request", "suppression_bulk_delete"},
		{"shieldSites.list", func() (any, error) { return c.ShieldSitesList(ctx) },
			"GET", "/api/v1/teams/KjkAJW/shield_sites", "", "", "shield_site_list"},
		{"shieldSites.get", func() (any, error) { return c.ShieldSitesGet(ctx, shieldSiteID) },
			"GET", "/api/v1/shield_sites/ShLdSt", "", "", "shield_site"},
		{"shieldSites.create", func() (any, error) {
			return c.ShieldSitesCreate(ctx, asMap(t, "shield_site_create_request"))
		}, "POST", "/api/v1/teams/KjkAJW/shield_sites", "", "shield_site_create_request", "shield_site_created"},
		{"shieldSites.update", func() (any, error) {
			return c.ShieldSitesUpdate(ctx, shieldSiteID, asMap(t, "shield_site_update_request"))
		}, "PATCH", "/api/v1/shield_sites/ShLdSt", "", "shield_site_update_request", "shield_site_updated"},
		{"shieldSites.rotateSecret", func() (any, error) { return c.ShieldSitesRotateSecret(ctx, shieldSiteID) },
			"POST", "/api/v1/shield_sites/ShLdSt/rotate_secret", "", "", "shield_site_rotated"},
		{"shieldSites.delete", func() (any, error) { return c.ShieldSitesDelete(ctx, shieldSiteID) },
			"DELETE", "/api/v1/shield_sites/ShLdSt", "", "", "empty"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			*reqs = nil
			*respond = loadFixture(t, tc.response)
			got, err := tc.call()
			if err != nil {
				t.Fatal(err)
			}
			if len(*reqs) != 1 {
				t.Fatalf("requests = %d", len(*reqs))
			}
			r := (*reqs)[0]
			if r.method != tc.method || r.path != tc.path {
				t.Fatalf("got %s %s, want %s %s", r.method, r.path, tc.method, tc.path)
			}
			if r.query != tc.query {
				t.Fatalf("query = %q, want %q", r.query, tc.query)
			}
			if tc.request == "" {
				if len(r.body) != 0 {
					t.Fatalf("unexpected body %s", r.body)
				}
			} else {
				var sent any
				if err := json.Unmarshal(r.body, &sent); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(sent, loadJSON(t, tc.request)) {
					t.Fatalf("body = %s", r.body)
				}
			}
			equalJSON(t, got, tc.response)
		})
	}
}

func TestCatalogBulkSendHeaders(t *testing.T) {
	ctx := context.Background()
	c, reqs, respond := newCatalogServer(t)
	*respond = loadFixture(t, "bulk_send_accepted")

	if _, err := c.EmailsSendBulk(ctx, asMap(t, "bulk_send_request"), &SendOptions{ClusterID: clusterID}); err != nil {
		t.Fatal(err)
	}
	r := (*reqs)[0]
	if r.path != "/api/v1/emails/bulk" {
		t.Fatalf("path = %s", r.path)
	}
	if r.header.Get("X-Capsule-Cluster-Id") != clusterID {
		t.Fatalf("X-Capsule-Cluster-Id = %q", r.header.Get("X-Capsule-Cluster-Id"))
	}
	if r.header.Get("Idempotency-Key") != "" {
		t.Fatalf("Idempotency-Key = %q", r.header.Get("Idempotency-Key"))
	}

	if _, err := c.EmailsSendBulk(ctx, asMap(t, "bulk_send_request")); err != nil {
		t.Fatal(err)
	}
	if got := (*reqs)[1].header.Get("X-Capsule-Cluster-Id"); got != "" {
		t.Fatalf("X-Capsule-Cluster-Id without option = %q", got)
	}
}

func TestCatalogQueryOmitsUnset(t *testing.T) {
	ctx := context.Background()
	c, reqs, respond := newCatalogServer(t)
	*respond = []byte("[]")

	calls := []func() (any, error){
		func() (any, error) { return c.EmailsListBulk(ctx, nil) },
		func() (any, error) { return c.IPPoolsList(ctx, &IPPoolsListOptions{}) },
		func() (any, error) { return c.OutboundMessagesList(ctx, nil) },
		func() (any, error) { return c.SupportTicketsList(ctx, &SupportTicketsListOptions{}) },
		func() (any, error) { return c.AnalyticsGet(ctx, &AnalyticsOptions{Dimension: "mx_provider"}) },
	}
	for _, call := range calls {
		if _, err := call(); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"", "", "", "", "dimension=mx_provider"}
	for i, r := range *reqs {
		if r.query != want[i] {
			t.Fatalf("%s query = %q, want %q", r.path, r.query, want[i])
		}
	}
}

func TestCatalogRequiredQuery(t *testing.T) {
	ctx := context.Background()
	c, reqs, _ := newCatalogServer(t)
	if _, err := c.RecipientsGet(ctx, ""); err == nil || !strings.Contains(err.Error(), "email") {
		t.Fatalf("err = %v", err)
	}
	if _, err := c.SendingDomainsCanISendThisResult(ctx, sendingDomainID, ""); err == nil || !strings.Contains(err.Error(), "token") {
		t.Fatalf("err = %v", err)
	}
	if len(*reqs) != 0 {
		t.Fatalf("requests = %d", len(*reqs))
	}
}

func TestOutboundMessagesRawAndAttachment(t *testing.T) {
	ctx := context.Background()
	c, reqs, respond := newCatalogServer(t)

	source := "From: hello@mail.example.com\r\nSubject: Your receipt\r\n\r\nhello\r\n"
	*respond = []byte(source)
	got, err := c.OutboundMessagesRaw(ctx, outboundMessageID)
	if err != nil {
		t.Fatal(err)
	}
	if got != source {
		t.Fatalf("raw = %q", got)
	}
	if r := (*reqs)[0]; r.method != "GET" || r.path != "/api/v1/outbound_messages/OuTbMs/raw" {
		t.Fatalf("got %s %s", r.method, r.path)
	}

	*respond = []byte("png")
	file, err := c.OutboundMessagesDownloadAttachment(ctx, outboundMessageID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if string(file) != "png" {
		t.Fatalf("attachment = %q", file)
	}
	if r := (*reqs)[1]; r.method != "GET" || r.path != "/api/v1/outbound_messages/OuTbMs/attachments/1" {
		t.Fatalf("got %s %s", r.method, r.path)
	}
}
