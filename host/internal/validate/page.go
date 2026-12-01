package validate

import (
	"net/url"
	"strings"
	"unicode"
)

var defaultPorts = map[string]string{"http": "80", "https": "443"}

// CanonicalPage reduces a URL to scheme, host, port and path: the key of a page.
func CanonicalPage(raw string) (string, error) {
	if !textBetween(raw, 1, MaxURL) {
		return "", invalid("url must be 1 to %d characters", MaxURL)
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", invalid("url must be a valid http or https address")
	}
	host := strings.Map(unicode.ToLower, u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port := u.Port(); port != "" && port != defaultPorts[u.Scheme] {
		host += ":" + port
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	page := u.Scheme + "://" + host + path
	if jsLen(page) > MaxURL {
		return "", invalid("canonical url exceeds %d characters", MaxURL)
	}
	return page, nil
}
