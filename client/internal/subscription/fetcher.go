package subscription

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"jeemi/internal/subscriptionformat"
)

const (
	maxRemoteURLLength = 8192
	maxRedirects       = 8
)

type FetchedContent struct {
	Contents      []byte
	Format        Format
	SuggestedName string
	RemoteProfile RemoteProfile
	profileFields map[string]bool
}

type Fetcher interface {
	Fetch(ctx context.Context, sourceURL string) (FetchedContent, error)
}

type HTTPFetcher struct {
	Client     *http.Client
	nodeSource bool
}

// NewNodeSourceFetcher shares HTTP limits and redirect policy with ordinary
// subscriptions. chainproxy.Parse validates the body, including bare node
// objects and lists that cannot be installed as a complete profile.
func NewNodeSourceFetcher() Fetcher {
	f := NewHTTPFetcher()
	f.nodeSource = true
	return f
}

func NewHTTPFetcher() *HTTPFetcher {
	return &HTTPFetcher{Client: &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("subscription redirect limit exceeded")
			}
			if _, err := validateRemoteURL(request.URL.String()); err != nil {
				return fmt.Errorf("subscription redirect target is invalid")
			}
			request.Header.Del("Referer")
			return nil
		},
	}}
}

func (f *HTTPFetcher) Fetch(ctx context.Context, sourceURL string) (FetchedContent, error) {
	parsed, err := validateRemoteURL(sourceURL)
	if err != nil {
		return FetchedContent{}, err
	}
	fixSubscriptionQuery(parsed)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return FetchedContent{}, fmt.Errorf("create subscription request")
	}
	request.Header.Set("Accept", "application/yaml, application/x-yaml, application/json, text/yaml, text/plain, */*")
	request.Header.Set("User-Agent", "Jeemi subscription client")
	client := f.Client
	if client == nil {
		client = NewHTTPFetcher().Client
	}
	response, err := client.Do(request)
	if err != nil {
		return FetchedContent{}, fmt.Errorf("fetch subscription configuration")
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return FetchedContent{}, fmt.Errorf("subscription server returned HTTP %d", response.StatusCode)
	}
	if response.ContentLength > maxSubscriptionBytes {
		return FetchedContent{}, fmt.Errorf("subscription response exceeds the %d byte limit", maxSubscriptionBytes)
	}
	contents, err := io.ReadAll(io.LimitReader(response.Body, maxSubscriptionBytes+1))
	if err != nil {
		return FetchedContent{}, fmt.Errorf("read subscription response")
	}
	if len(contents) > maxSubscriptionBytes {
		return FetchedContent{}, fmt.Errorf("subscription response exceeds the %d byte limit", maxSubscriptionBytes)
	}
	if f.nodeSource {
		return FetchedContent{Contents: contents}, nil
	}
	normalized, err := subscriptionformat.NormalizeRemote(contents)
	if err != nil {
		return FetchedContent{}, err
	}
	format := detectRemoteFormat(response.Request.URL, normalized)
	metadata := parseResponseMetadata(response.Header)
	return FetchedContent{
		Contents:      contents,
		Format:        format,
		SuggestedName: metadata.SuggestedName,
		RemoteProfile: metadata.Profile,
		profileFields: metadata.fields,
	}, nil
}

func validateRemoteURL(value string) (*url.URL, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > maxRemoteURLLength {
		return nil, fmt.Errorf("subscription URL is empty or too long")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("subscription URL must use http or https")
	}
	if parsed.User != nil && parsed.User.Username() == "" {
		return nil, fmt.Errorf("subscription URL credentials are invalid")
	}
	parsed.Fragment = ""
	return parsed, nil
}

// A few subscription generators append &flag=... to a path with no '?'. Do
// not unescape or re-encode the query (order, '+', escapes and duplicates can
// be signed). Only fix the local request URL, not the stored subscription URL.
func fixSubscriptionQuery(u *url.URL) {
	if u.RawQuery != "" || u.ForceQuery {
		return
	}
	path, query, ok := strings.Cut(u.EscapedPath(), "&")
	if !ok || path == "" || strings.Contains(query, "/") {
		return
	}
	first, _, _ := strings.Cut(query, "&")
	key, _, hasValue := strings.Cut(first, "=")
	if !hasValue {
		return
	}
	switch strings.ToLower(key) {
	case "token", "flag", "target", "type", "client", "format", "clash", "config", "sub", "udp", "emoji", "filename":
	default:
		return
	}
	values, err := url.ParseQuery(query)
	if err != nil || values.Get(key) == "" {
		return
	}
	decoded, err := url.PathUnescape(path)
	if err != nil {
		return
	}
	u.Path, u.RawPath, u.RawQuery = decoded, path, query
}

func detectRemoteFormat(sourceURL *url.URL, result subscriptionformat.Result) Format {
	// Storage suffixes describe the actual body. A server's MIME type or URL
	// extension is not evidence of the subscription's syntax.
	if result.Report.Format != "mihomo" {
		return FormatText
	}
	trimmed := bytes.TrimSpace(result.Contents)
	if bytes.HasPrefix(trimmed, []byte("{")) && json.Valid(trimmed) {
		return FormatJSON
	}
	extension := strings.ToLower(filepath.Ext(sourceURL.Path))
	switch extension {
	case ".txt", ".conf":
		return FormatText
	}
	return FormatYAML
}
