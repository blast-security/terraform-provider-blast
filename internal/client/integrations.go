package client

import (
	"context"
	"net/http"
	"net/url"
)

// ---------- integrations (/integrations) ----------

// Integration is returned by GET /integrations and GET /integrations/{id}.
// Integrations are tenant-wide; x-project-id is accepted but ignored by the API.
type Integration struct {
	ID               string `json:"id"`
	Type             string `json:"type"`
	Name             string `json:"name"`
	DisplayName      string `json:"displayName"`
	Status           string `json:"status"`
	Connected        bool   `json:"connected"`
	LastTestedAt     string `json:"lastTestedAt"`
	LastErrorMessage string `json:"lastErrorMessage"`
	LastErrorAt      string `json:"lastErrorAt"`
	LastEditedAt     string `json:"lastEditedAt"`
}

// WebhookAuthentication is the response-side authentication block.
// Secrets (token, password, header value) are write-only and are never returned.
type WebhookAuthentication struct {
	Method     string `json:"method"`
	Username   string `json:"username,omitempty"`
	HeaderName string `json:"headerName,omitempty"`
}

// WebhookHeaderName is a single additional-header entry in the response.
// Header values are write-only and never returned; only the name is present.
type WebhookHeaderName struct {
	Name string `json:"name"`
}

// Webhook is returned by GET /integrations/webhooks and GET /integrations/webhooks/{id}.
type Webhook struct {
	ID                string                `json:"id"`
	IntegrationID     string                `json:"integrationId"`
	Name              string                `json:"name"`
	PayloadURL        string                `json:"payloadUrl"`
	Authentication    WebhookAuthentication `json:"authentication"`
	AdditionalHeaders []WebhookHeaderName   `json:"additionalHeaders"`
	ShareAuditLogs    bool                  `json:"shareAuditLogs"`
}

func (c *Client) GetIntegration(ctx context.Context, project, id string) (*Integration, error) {
	var out Integration
	err := c.Do(ctx, http.MethodGet, "/integrations/"+url.PathEscape(id), RequestOptions{ProjectID: project}, nil, &out)
	return &out, err
}

func (c *Client) ListIntegrations(ctx context.Context, project, intType string) ([]Integration, error) {
	var out struct {
		Data []Integration `json:"data"`
	}
	opts := RequestOptions{ProjectID: project}
	if intType != "" {
		opts.Query = url.Values{"type": {intType}}
	}
	err := c.Do(ctx, http.MethodGet, "/integrations", opts, nil, &out)
	if out.Data == nil {
		out.Data = []Integration{}
	}
	return out.Data, err
}

func (c *Client) GetWebhook(ctx context.Context, project, id string) (*Webhook, error) {
	var out Webhook
	err := c.Do(ctx, http.MethodGet, "/integrations/webhooks/"+url.PathEscape(id), RequestOptions{ProjectID: project}, nil, &out)
	return &out, err
}

func (c *Client) ListWebhooks(ctx context.Context, project string) ([]Webhook, error) {
	var out struct {
		Data []Webhook `json:"data"`
	}
	err := c.Do(ctx, http.MethodGet, "/integrations/webhooks", RequestOptions{ProjectID: project}, nil, &out)
	if out.Data == nil {
		out.Data = []Webhook{}
	}
	return out.Data, err
}
