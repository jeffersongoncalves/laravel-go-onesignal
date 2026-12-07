// Package onesignal is a OneSignal API client for Laravel for Go: push, email and SMS
// notifications, segments, users, templates and app info.
package onesignal

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from ONESIGNAL_* env vars.
type Config struct {
	// AppID (ONESIGNAL_APP_ID).
	AppID string
	// RESTAPIKey (ONESIGNAL_REST_API_KEY) is sent as "Authorization: Basic <key>".
	RESTAPIKey string
	// APIURL (ONESIGNAL_API_URL), default https://api.onesignal.com.
	APIURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{APIURL: "https://api.onesignal.com"} }

// APIError is a call OneSignal refused: its first error (or error), the HTTP status and the whole
// body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads ONESIGNAL_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.AppID = env.String("ONESIGNAL_APP_ID", "")
	cfg.RESTAPIKey = env.String("ONESIGNAL_REST_API_KEY", "")
	cfg.APIURL = cmp.Or(env.String("ONESIGNAL_API_URL", ""), cfg.APIURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

// Request is any call; query may be nil, body is sent as JSON when not nil.
func (c *Client) Request(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.APIURL, "/")).AcceptJSON().
		Header("Authorization", "Basic "+c.config.RESTAPIKey)
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		var first string
		if errs, ok := data["errors"].([]any); ok && len(errs) > 0 {
			first, _ = errs[0].(string)
		}
		message, _ := data["error"].(string)
		message = cmp.Or(first, message, fmt.Sprintf("OneSignal API error (HTTP %d).", res.Status))
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

func (c *Client) app(q url.Values) url.Values {
	if q == nil {
		q = url.Values{}
	}
	q.Set("app_id", c.config.AppID)
	return q
}

func (c *Client) appPath(suffix string) string { return "/api/v1/apps/" + c.config.AppID + suffix }

func paging(limit, offset int) url.Values {
	return url.Values{"limit": {strconv.Itoa(limit)}, "offset": {strconv.Itoa(offset)}}
}

// Notification is a notification for Send; texts are sent as English (en). The audience is the
// first set of Aliases (+Channel), PlayerIDs, Emails, Segments; none means the "Subscribed Users"
// segment. Empty fields aren't sent.
type Notification struct {
	Message string
	Heading string
	URL     string
	Data    map[string]any
	// Segments are segment names.
	Segments []string
	// Emails are email tokens.
	Emails []string
	// PlayerIDs are legacy subscription (player) ids.
	PlayerIDs []string
	// Aliases is e.g. {"external_id": ["u1"]}, on Channel (push, email, sms).
	Aliases map[string]any
	Channel string
	// SendAfter is e.g. "2026-12-24 09:00:00 GMT-0300".
	SendAfter string
	// TTL is in seconds.
	TTL int
}

// Send sends a notification.
func (c *Client) Send(ctx context.Context, n Notification) (map[string]any, error) {
	body := map[string]any{"app_id": c.config.AppID, "contents": map[string]any{"en": n.Message}}
	if n.Heading != "" {
		body["headings"] = map[string]any{"en": n.Heading}
	}
	if n.URL != "" {
		body["url"] = n.URL
	}
	if n.Data != nil {
		body["data"] = n.Data
	}
	switch {
	case n.Aliases != nil:
		body["include_aliases"], body["target_channel"] = n.Aliases, n.Channel
	case len(n.PlayerIDs) > 0:
		body["include_player_ids"] = n.PlayerIDs
	case len(n.Emails) > 0:
		body["include_email_tokens"] = n.Emails
	case len(n.Segments) > 0:
		body["included_segments"] = n.Segments
	default:
		body["included_segments"] = []string{"Subscribed Users"}
	}
	if n.SendAfter != "" {
		body["send_after"] = n.SendAfter
	}
	if n.TTL > 0 {
		body["ttl"] = n.TTL
	}
	return c.Request(ctx, http.MethodPost, "/api/v1/notifications", nil, body)
}

func (c *Client) Notifications(ctx context.Context, limit, offset int) (map[string]any, error) {
	return c.Request(ctx, http.MethodGet, "/api/v1/notifications", c.app(paging(limit, offset)), nil)
}

func (c *Client) Notification(ctx context.Context, id string) (map[string]any, error) {
	return c.Request(ctx, http.MethodGet, "/api/v1/notifications/"+id, c.app(nil), nil)
}

// Cancel cancels a scheduled notification.
func (c *Client) Cancel(ctx context.Context, id string) (map[string]any, error) {
	return c.Request(ctx, http.MethodDelete, "/api/v1/notifications/"+id, c.app(nil), nil)
}

func (c *Client) Segments(ctx context.Context, limit, offset int) (map[string]any, error) {
	return c.Request(ctx, http.MethodGet, c.appPath("/segments"), paging(limit, offset), nil)
}

// CreateSegment creates a segment; nil filters mean everyone with a session (session_count > 0).
func (c *Client) CreateSegment(ctx context.Context, name string, filters []map[string]any) (map[string]any, error) {
	if filters == nil {
		filters = []map[string]any{{"field": "session_count", "relation": ">", "value": "0"}}
	}
	return c.Request(ctx, http.MethodPost, c.appPath("/segments"), nil, map[string]any{"name": name, "filters": filters})
}

func (c *Client) DeleteSegment(ctx context.Context, id string) (map[string]any, error) {
	return c.Request(ctx, http.MethodDelete, c.appPath("/segments/"+id), nil, nil)
}

// User returns a user by alias (aliasLabel: external_id, onesignal_id, or a custom label).
func (c *Client) User(ctx context.Context, aliasID, aliasLabel string) (map[string]any, error) {
	return c.Request(ctx, http.MethodGet, c.appPath("/users/by/"+aliasLabel+"/"+aliasID), nil, nil)
}

// CreateUser creates a user; empty externalID / email and nil tags aren't sent.
func (c *Client) CreateUser(ctx context.Context, externalID, email string, tags map[string]any) (map[string]any, error) {
	body := map[string]any{}
	if externalID != "" {
		body["identity"] = map[string]any{"external_id": externalID}
	}
	if email != "" {
		body["subscriptions"] = []map[string]any{{"type": "Email", "token": email}}
	}
	if tags != nil {
		body["tags"] = tags
	}
	return c.Request(ctx, http.MethodPost, c.appPath("/users"), nil, body)
}

func (c *Client) DeleteUser(ctx context.Context, aliasID, aliasLabel string) (map[string]any, error) {
	return c.Request(ctx, http.MethodDelete, c.appPath("/users/by/"+aliasLabel+"/"+aliasID), nil, nil)
}

func (c *Client) Templates(ctx context.Context, limit, offset int) (map[string]any, error) {
	return c.Request(ctx, http.MethodGet, "/api/v1/templates", c.app(paging(limit, offset)), nil)
}

func (c *Client) Template(ctx context.Context, id string) (map[string]any, error) {
	return c.Request(ctx, http.MethodGet, "/api/v1/templates/"+id, c.app(nil), nil)
}

// CreateTemplate creates a template; empty message / heading aren't sent.
func (c *Client) CreateTemplate(ctx context.Context, name, message, heading string) (map[string]any, error) {
	body := map[string]any{"app_id": c.config.AppID, "name": name}
	if message != "" {
		body["contents"] = map[string]any{"en": message}
	}
	if heading != "" {
		body["headings"] = map[string]any{"en": heading}
	}
	return c.Request(ctx, http.MethodPost, "/api/v1/templates", nil, body)
}

// AppInfo returns the configured app.
func (c *Client) AppInfo(ctx context.Context) (map[string]any, error) {
	return c.Request(ctx, http.MethodGet, c.appPath(""), nil, nil)
}
