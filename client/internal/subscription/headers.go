package subscription

import (
	"encoding/base64"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxJavaScriptSafeInteger int64 = 9_007_199_254_740_991

type responseMetadata struct {
	SuggestedName string
	Profile       RemoteProfile
	fields        map[string]bool
}

func parseResponseMetadata(headers http.Header) responseMetadata {
	profileTitle := decodeHeaderText(headers.Get("Profile-Title"))
	metadata := responseUserinfo(headers)
	if interval, ok := parseBoundedInteger(headers.Get("Profile-Update-Interval"), 1, 24*365); ok {
		metadata.Profile.UpdateIntervalHours = int(interval)
	}
	if profileTitle != "" {
		metadata.SuggestedName = profileTitle
	}
	if metadata.SuggestedName == "" {
		metadata.SuggestedName = dispositionName(headers.Get("Content-Disposition"))
	}
	return metadata
}

// Object storage and reverse proxies can prefix subscription metadata.
// Never let map iteration order or a similarly named header decide the quota.
func responseUserinfo(headers http.Header) responseMetadata {
	const canonical = "subscription-userinfo"
	var keys []string
	for key := range headers {
		lower := strings.ToLower(key)
		if lower == canonical || strings.HasSuffix(lower, "-"+canonical) {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := strings.EqualFold(keys[i], canonical), strings.EqualFold(keys[j], canonical)
		if a != b {
			return a
		}
		return keys[i] < keys[j]
	})
	var name string
	for _, key := range keys {
		candidate := parseSubscriptionUserinfo(strings.Join(headers[key], ";"))
		if name == "" {
			name = candidate.SuggestedName
		}
		if candidate.Profile.HasTraffic || candidate.fields["expire"] {
			candidate.SuggestedName = name
			return candidate
		}
	}
	return responseMetadata{SuggestedName: name, fields: map[string]bool{}}
}

func parseSubscriptionUserinfo(value string) responseMetadata {
	var profile RemoteProfile
	var name string
	seen := make(map[string]bool)
	for _, item := range strings.Split(value, ";") {
		key, raw, found := strings.Cut(item, "=")
		if !found {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if seen[key] {
			continue
		}
		raw = strings.TrimSpace(raw)
		switch key {
		case "upload", "download":
			if parsed, ok := parseTrafficBytes(raw); ok {
				if key == "upload" {
					profile.UploadBytes = parsed
				} else {
					profile.DownloadBytes = parsed
				}
				seen[key], profile.HasTraffic = true, true
			}
		case "total":
			if parsed, ok := parseBoundedInteger(raw, 0, maxJavaScriptSafeInteger); ok {
				profile.TotalBytes = parsed
				seen[key], profile.HasTraffic = true, true
			}
		case "expire":
			if parsed, ok := parseBoundedInteger(raw, 0, maxJavaScriptSafeInteger); ok {
				profile.ExpiresAt = parsed
				seen[key] = true
			}
		case "name":
			name = decodeHeaderText(raw)
			seen[key] = name != ""
		}
	}
	return responseMetadata{SuggestedName: name, Profile: profile, fields: seen}
}

// A valid zero resets a counter or expiry. Missing or malformed fields in
// a partial response must not clear the last observation for this URL.
func (f FetchedContent) updatedProfile(previous RemoteProfile, now string) RemoteProfile {
	p, fields := f.RemoteProfile, f.profileFields
	if !p.hasObservedValues() && !fields["expire"] {
		return previous
	}
	if fields != nil {
		if !fields["upload"] {
			p.UploadBytes = previous.UploadBytes
		}
		if !fields["download"] {
			p.DownloadBytes = previous.DownloadBytes
		}
		if !fields["total"] {
			p.TotalBytes = previous.TotalBytes
		}
		p.HasTraffic = p.HasTraffic || previous.HasTraffic
		if !fields["expire"] {
			p.ExpiresAt = previous.ExpiresAt
		}
		if p.UpdateIntervalHours == 0 {
			p.UpdateIntervalHours = previous.UpdateIntervalHours
		}
	}
	return observedRemoteProfile(p, now)
}

// A few panels report fractional bytes. Truncate the decimal part before
// parsing the integer so a value near 2^53 cannot round up by one byte.
func parseTrafficBytes(value string) (int64, bool) {
	whole, fraction, decimal := strings.Cut(value, ".")
	if decimal {
		if whole != strings.TrimSpace(whole) || fraction == "" || strings.IndexFunc(fraction, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return 0, false
		}
		if whole == "" {
			whole = "0"
		}
		if strings.HasPrefix(whole, "-") {
			return 0, false
		}
	}
	return parseBoundedInteger(whole, 0, maxJavaScriptSafeInteger)
}

func parseBoundedInteger(value string, minimum, maximum int64) (int64, bool) {
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || parsed < minimum || parsed > maximum {
		return 0, false
	}
	return parsed, true
}

func decodeHeaderText(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(value), "base64:") {
		encoded := strings.TrimSpace(value[len("base64:"):])
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			decoded, err = base64.RawStdEncoding.DecodeString(encoded)
		}
		if err != nil {
			decoded, err = base64.URLEncoding.DecodeString(encoded)
		}
		if err != nil {
			decoded, err = base64.RawURLEncoding.DecodeString(encoded)
		}
		if err != nil {
			return ""
		}
		value = string(decoded)
	}
	return cleanSuggestedName(value)
}

func cleanSuggestedName(value string) string {
	if !utf8.ValidString(value) || strings.Contains(value, "://") {
		return ""
	}
	for _, character := range value {
		if unicode.IsControl(character) {
			return ""
		}
	}
	value = strings.Join(strings.Fields(value), " ")
	if value == "" {
		return ""
	}
	runes := []rune(value)
	if len(runes) > maxSubscriptionNameLength {
		runes = runes[:maxSubscriptionNameLength]
	}
	return string(runes)
}

func (profile RemoteProfile) hasObservedValues() bool {
	return profile.HasTraffic || profile.ExpiresAt > 0 || profile.UpdateIntervalHours > 0
}
