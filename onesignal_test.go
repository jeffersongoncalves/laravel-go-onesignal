package onesignal_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-onesignal"
)

func client() *onesignal.Client {
	cfg := onesignal.DefaultConfig()
	cfg.AppID, cfg.RESTAPIKey = "app-1", "rest"
	return onesignal.WithConfig(cfg)
}

func TestSendsAndManages(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{onesignal.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"id": "n1"}))
	ctx := app.Context()
	c := client()

	if res, err := c.Send(ctx, onesignal.Notification{Message: "Hello", Heading: "Hi"}); err != nil || res["id"] != "n1" {
		t.Fatalf("send = %v, %v", res, err)
	}
	if _, err := c.Send(ctx, onesignal.Notification{Message: "Order shipped",
		Aliases: map[string]any{"external_id": []string{"u1"}}, Channel: "push", TTL: 3600}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Cancel(ctx, "n1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.User(ctx, "u1", "external_id"); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	body, _ := sent[0].JSON[map[string]any]()
	if sent[0].URL != "https://api.onesignal.com/api/v1/notifications" || !sent[0].HasHeader("Authorization", "Basic rest") ||
		!reflect.DeepEqual(body, map[string]any{"app_id": "app-1", "contents": map[string]any{"en": "Hello"},
			"headings": map[string]any{"en": "Hi"}, "included_segments": []any{"Subscribed Users"}}) {
		t.Errorf("sent[0] = %s %v %v", sent[0].URL, sent[0].Header, body)
	}
	aliased, _ := sent[1].JSON[map[string]any]()
	if !reflect.DeepEqual(aliased["include_aliases"], map[string]any{"external_id": []any{"u1"}}) ||
		aliased["target_channel"] != "push" || aliased["ttl"] != float64(3600) {
		t.Errorf("aliased = %v", aliased)
	}
	if sent[2].Method != "DELETE" || sent[2].URL != "https://api.onesignal.com/api/v1/notifications/n1?app_id=app-1" {
		t.Errorf("sent[2] = %s %s", sent[2].Method, sent[2].URL)
	}
	if sent[3].URL != "https://api.onesignal.com/api/v1/apps/app-1/users/by/external_id/u1" {
		t.Errorf("sent[3] = %s", sent[3].URL)
	}
}

func TestReportsErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{
		"errors": []any{"Message Notifications must have English language content"}}).WithStatus(400))

	_, err := client().Send(app.Context(), onesignal.Notification{})
	var api *onesignal.APIError
	if !errors.As(err, &api) || api.Status != 400 || api.Message != "Message Notifications must have English language content" {
		t.Errorf("err = %v", err)
	}
}
