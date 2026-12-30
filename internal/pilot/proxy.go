package pilot

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strings"

	xproxy "golang.org/x/net/proxy"
)

// ProxyClient returns the client a task's requests go through: base (which
// may be nil, for the default client) when proxy is empty, else one that
// sends them through the proxy the Config.Proxy URL names —
//
//	http://host:port     an HTTP proxy (https:// also: TLS to the proxy)
//	socks5://host:port   a SOCKS5 proxy, names resolved on the proxy
//
// A proxy Pinky cannot read is ignored: the request goes straight out, as
// it would with no proxy.
func ProxyClient(base *http.Client, proxy string) *http.Client {
	proxy = strings.TrimSpace(proxy)
	if proxy == "" {
		return base
	}
	u, err := url.Parse(proxy)
	if err != nil || u.Host == "" {
		return base
	}
	tr, _ := http.DefaultTransport.(*http.Transport)
	if tr == nil {
		return base
	}
	tr = tr.Clone()
	switch u.Scheme {
	case "http", "https":
		tr.Proxy = http.ProxyURL(u)
	case "socks5", "socks5h":
		d, err := xproxy.FromURL(u, xproxy.Direct)
		if err != nil {
			return base
		}
		if cd, ok := d.(xproxy.ContextDialer); ok {
			tr.DialContext = cd.DialContext
		} else {
			tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				return d.Dial(network, addr)
			}
		}
		tr.Proxy = nil
	default:
		return base
	}
	c := *http.DefaultClient
	c.Transport = tr
	if base != nil {
		c = *base
		c.Transport = tr
	}
	return &c
}
