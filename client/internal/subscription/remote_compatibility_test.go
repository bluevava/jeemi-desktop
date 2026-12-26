package subscription

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRemoteMetadataCompatibility(t *testing.T) {
	h := http.Header{}
	h.Set("Content-Disposition", `attachment; filename="other.yaml"; filename*=UTF-8'en'%E8%AE%A2%E9%98%85%20A%2BB.yaml`)
	h.Set("X-Amz-Meta-Subscription-Userinfo", "upload=21679083060.1; download=5684389285.4; total=85899345920; expire=1800801383")
	h.Set("NotSubscription-Userinfo", "total=1")
	h.Set("Profile-Update-Interval", "18446744073709551615")
	got := parseResponseMetadata(h)
	if got.SuggestedName != "订阅 A+B.yaml" || got.Profile != (RemoteProfile{UploadBytes: 21679083060, DownloadBytes: 5684389285, TotalBytes: 85899345920, ExpiresAt: 1800801383, HasTraffic: true}) {
		t.Fatalf("unexpected metadata %#v", got)
	}
	h.Set("Subscription-Userinfo", "upload=broken; upload=3.25; upload=400; name=from info")
	h.Add("Subscription-Userinfo", "total=0; download=0.1")
	got = parseResponseMetadata(h)
	if got.SuggestedName != "from info" || got.Profile.UploadBytes != 3 || got.Profile.TotalBytes != 0 || got.Profile.DownloadBytes != 0 || got.Profile.ExpiresAt != 0 {
		t.Fatal("standard userinfo did not take precedence")
	}
	h.Set("Profile-Title", "base64:"+base64.RawURLEncoding.EncodeToString([]byte("优先标题🚀")))
	if parseResponseMetadata(h).SuggestedName != "优先标题🚀" {
		t.Fatal("lost title precedence")
	}
	h = http.Header{"Notsubscription-Userinfo": {"download=123"}}
	if parseResponseMetadata(h).Profile.hasObservedValues() {
		t.Fatal("matched a partial header name")
	}
}

func TestRemoteMetadataNamesAreDisplayTextOnly(t *testing.T) {
	for header, want := range map[string]string{
		`attachment; FileName="My; \"Work\".yaml"`:                 `My; "Work".yaml`,
		`attachment; filename*=UTF-8''%FF; filename=normal.yaml`:   "normal.yaml",
		`attachment; filename=first.yaml; filename*=UTF-8''bad%ZZ`: "first.yaml",
		`attachment; filename*=UTF-8''%2E%2E%2Fsecret`:             "",
		`attachment; filename*=utf-8''%0D%0Aprivate`:               "",
		`attachment; filename=../token.yaml`:                       "",
		`attachment; filename*=UTF-8''%E6%9C%BA%E5%9C%BA.yaml`:     "机场.yaml",
	} {
		if got := dispositionName(header); got != want {
			t.Errorf("filename %q want %q", got, want)
		}
	}
	for _, value := range []string{"-0.5", "-99", "NaN", "Inf", "1.2.3", "9007199254740992.0", "1.a", "3 .5"} {
		if parseSubscriptionUserinfo("upload=" + value).Profile.HasTraffic {
			t.Errorf("bad number %q", value)
		}
	}
	if v, ok := parseTrafficBytes("9007199254740990.999"); !ok || v != 9007199254740990 {
		t.Fatal("rounded fractional bytes")
	}
}

func TestSubscriptionQueryCorrectionPreservesURLBytes(t *testing.T) {
	for source, want := range map[string]string{
		"/sub&token=A%2Bb+%2F&flag=clash&flag=meta": "/sub?token=A%2Bb+%2F&flag=clash&flag=meta",
		"/path%2Fsub&target=clash":                  "/path%2Fsub?target=clash",
		"/a%26token=literal":                        "/a%26token=literal",
		"/a&token=literal?x=1":                      "/a&token=literal?x=1",
		"/a&b=c":                                    "/a&b=c",
		"/a&token=x/file":                           "/a&token=x/file",
		"/a&flag=":                                  "/a&flag=",
	} {
		u, err := url.Parse("https://example.invalid" + source)
		if err != nil {
			t.Fatal(err)
		}
		fixSubscriptionQuery(u)
		if u.RequestURI() != want {
			t.Errorf("request URI %q want %q", u.RequestURI(), want)
		}
	}
}

func TestRemoteProviderOnlyProfileAndInvalidRefresh(t *testing.T) {
	const body = "\ufeff\ufeff# provider only\r\nproxy-providers: {}\r\nx-vendor: true\r\n"
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sub" || r.URL.RawQuery != "flag=clash&token=fixture%2B" {
			t.Error("request not corrected")
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Disposition", `attachment; filename*=UTF-8''Test%20Plan.yaml`)
		switch requests.Add(1) {
		case 1:
			w.Header().Set("X-Subscription-Userinfo", "upload=5;download=1.8;total=100;expire=1800801383")
			w.Header().Set("Profile-Update-Interval", "24")
		case 2:
			w.Header().Set("X-Subscription-Userinfo", "download=2.8;total=broken")
		default:
			w.Header().Set("X-Subscription-Userinfo", "download=100;total=200")
			fmt.Fprint(w, "success: false\ndetail: private-fixture")
			return
		}
		fmt.Fprint(w, body)
	}))
	defer server.Close()
	store, _ := newTestStore(t)
	m, err := NewManager(ManagerOptions{Store: store, IconDetector: &fixedIconDetector{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	link := server.URL + "/sub&flag=clash&token=fixture%2B"
	state, err := m.ImportURL(ctx, ImportURLInput{SourceURL: link, AutoUpdateIntervalMinutes: 30})
	if err != nil {
		t.Fatal(err)
	}
	first := state.Subscriptions[0]
	if first.Name != "Test Plan.yaml" || first.RemoteProfile.DownloadBytes != 1 || first.CurrentRevisionID != fmt.Sprintf("%x", sha256.Sum256([]byte(body))) || first.AutoUpdateIntervalMinutes != 30 {
		t.Fatal("incorrect metadata, interval or digest")
	}
	detail, err := m.Get(first.ID)
	if err != nil || detail.SourceURL != link {
		t.Fatal("input URL changed")
	}
	before, err := m.Refresh(ctx, first.ID)
	if err != nil || before.Subscriptions[0].CurrentRevisionID != first.CurrentRevisionID || before.Subscriptions[0].AutoUpdateIntervalMinutes != 30 {
		t.Fatal("metadata-only refresh failed", err)
	}
	if p := before.Subscriptions[0].RemoteProfile; p.DownloadBytes != 2 || p.UploadBytes != 5 || p.TotalBytes != 100 || p.ExpiresAt != 1800801383 || p.UpdateIntervalHours != 24 {
		t.Fatal("partial response lost a valid observation")
	}
	if _, err = m.Refresh(ctx, first.ID); err == nil || strings.Contains(err.Error(), "private-fixture") {
		t.Fatal("accepted or exposed error response")
	}
	after, err := m.State()
	if err != nil || !reflect.DeepEqual(before, after) || requests.Load() != 3 {
		t.Fatal("failed refresh changed the subscription or retried unexpectedly")
	}
}

func TestRemoteProfileExplicitResetAndSourceChange(t *testing.T) {
	store, _ := newTestStore(t)
	body := []byte("proxies: []\n")
	item, err := store.Create(createInput{
		Name: "Example", SourceKind: SourceURL, ImportMethod: ImportURL, SourceURL: "https://example.invalid/one",
		Format: FormatYAML, Contents: body,
		RemoteProfile: RemoteProfile{HasTraffic: true, DownloadBytes: 7, TotalBytes: 100, ExpiresAt: 1800801383},
	})
	if err != nil {
		t.Fatal(err)
	}
	input := UpdateInput{ID: item.ID, Name: item.Name, SourceURL: item.SourceURL}
	meta := parseSubscriptionUserinfo("download=0;expire=0")
	f := FetchedContent{Format: FormatYAML, Contents: body, RemoteProfile: meta.Profile, profileFields: meta.fields}
	updated, err := store.UpdateFromURL(input, f)
	if err != nil || updated.RemoteProfile.ExpiresAt != 0 || updated.RemoteProfile.DownloadBytes != 0 || updated.RemoteProfile.TotalBytes != 100 {
		t.Fatal("explicit reset failed", err)
	}
	input.SourceURL = "https://example.invalid/two"
	other, err := store.UpdateFromURL(input, FetchedContent{Format: FormatYAML, Contents: body})
	if err != nil || other.RemoteProfile != (RemoteProfile{}) {
		t.Fatal("copied account data to a different source", err)
	}
}
