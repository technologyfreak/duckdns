package duckdns

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const baseURL = "https://www.duckdns.org"

type ClientOption func(*Client)
type Client struct {
	HTTPClient *http.Client
	domain     string
	token      string
	ip         *net.IP
	ipv6       *net.IP
	verbose    bool
	clear      bool
}

func (c *Client) Update(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.query(), http.NoBody)
	if err != nil {
		return "", fmt.Errorf("request creation: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("response creation: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		all, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("status: %d: %s", resp.StatusCode, string(all))
	}

	all, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("response body: %w", err)
	}

	return strings.TrimSpace(string(all)), nil
}

func (c Client) query() string {
	var s strings.Builder

	fmt.Fprintf(&s, "%s/update?domains=%s&token=%s", baseURL, c.domain, c.token)

	if c.ip != nil {
		fmt.Fprintf(&s, "&ip=%s", c.ip.String())
	}
	if c.ipv6 != nil {
		fmt.Fprintf(&s, "&ipv6=%s", c.ipv6.String())
	}
	if c.verbose {
		s.WriteString("&verbose=true")
	}
	if c.clear {
		s.WriteString("&clear=true")
	}

	return s.String()
}

func New(domain, token string, opts ...ClientOption) *Client {
	q := &Client{
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
		domain:     domain,
		token:      token,
	}

	for _, opt := range opts {
		opt(q)
	}

	return q
}

func IP(ip net.IP) ClientOption {
	return func(q *Client) { q.ip = &ip }
}

func IPv6(ipv6 net.IP) ClientOption {
	return func(q *Client) { q.ipv6 = &ipv6 }
}

func Verbose() ClientOption {
	return func(q *Client) { q.verbose = true }
}

func Clear() ClientOption {
	return func(q *Client) { q.clear = true }
}
