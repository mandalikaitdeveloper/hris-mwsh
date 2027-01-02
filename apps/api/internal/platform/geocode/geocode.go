// Package geocode searches an address in Nominatim, and asks it for the address of a point (ADR 0029). The host of the
// setting is the whole allowlist of the outbound call. Neither the search text, the point, the address of the call, nor
// the answer reaches a log line or an error (S03).
package geocode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/ratelimit"
)

const (
	callTimeout = 5 * time.Second // C04
	maxBody     = 256 << 10       // S23
	maxHeader   = 16 << 10        // S23
	maxLabel    = 500             // characters: the limit of the address field
	maxPlaces   = 5
)

// ErrUnavailable says that the search is off, or that the service did not give a usable answer.
var ErrUnavailable = errors.New("geocode: address search unavailable")

// Config holds the two settings of the search. Without one of them the search is off.
type Config struct {
	URL       string // GEOCODER_URL: the base address, https, or http of this machine
	UserAgent string // GEOCODER_USER_AGENT: the name of the application, which the service asks for
}

// Place is one result of a search.
type Place struct {
	Label               string
	Latitude, Longitude float64
}

// Client asks the address service. One lives for the process, and it is safe for concurrent use.
type Client struct {
	// The two addresses below the base address of the setting. nil: both calls are off.
	search, reverse *url.URL
	allowed         func(netip.Addr) bool // the rule for a resolved address
	userAgent       string
	http            *http.Client
	lookup          resolve
	limiter         *ratelimit.Limiter
	cache           *cache
}

// New checks the settings and makes the client. It opens no connection. Its errors name no value (S04).
func New(config Config, limiter *ratelimit.Limiter) (*Client, error) {
	c := &Client{userAgent: config.UserAgent, limiter: limiter, cache: newCache(), lookup: net.DefaultResolver.LookupNetIP}
	c.http = &http.Client{
		Timeout: callTimeout,
		// No proxy: a proxy would connect for us, and the check of the address would see the proxy only.
		Transport: &http.Transport{
			DialContext: c.dial, ForceAttemptHTTP2: true, IdleConnTimeout: time.Minute, MaxResponseHeaderBytes: maxHeader,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	if config.URL == "" {
		return c, nil
	}
	endpoint, local, err := parseEndpoint(config.URL)
	if err != nil {
		return nil, err
	}
	if strings.ContainsFunc(config.UserAgent, unicode.IsControl) {
		return nil, errors.New("GEOCODER_USER_AGENT holds a control character")
	}
	if config.UserAgent != "" {
		c.search, c.reverse, c.allowed = endpoint.JoinPath("search"), endpoint.JoinPath("reverse"), public
		if local {
			c.allowed = thisMachine
		}
	}
	return c, nil
}

// parseEndpoint returns the base address of the setting.
func parseEndpoint(raw string) (endpoint *url.URL, local bool, err error) {
	u, err := url.Parse(raw)
	// The parse error quotes the address with its password, so the text here is our own.
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, false, errors.New("GEOCODER_URL is not a plain address with a host")
	}
	host := u.Hostname()
	local = host == "127.0.0.1" || host == "::1" || host == "localhost"
	if u.Scheme != "https" && (u.Scheme != "http" || !local) {
		return nil, false, errors.New("GEOCODER_URL is not an https address, or an http address of this machine")
	}
	// The check at the dial refuses such an address too. Here a wrong setting stops the start.
	if address, err := netip.ParseAddr(host); err == nil && !address.Unmap().IsLoopback() && !public(address) {
		return nil, false, errors.New("GEOCODER_URL names an internal address")
	}
	return u, local, nil
}

// Search returns at most 5 places in Indonesia. A kept answer costs no call. Otherwise the whole application sends
// one call per second, and a second one gets the rate_limited error of apierror. It returns ErrUnavailable when the
// service is off or fails, and the error of ctx when the request ends first.
func (c *Client) Search(ctx context.Context, query string) ([]Place, error) {
	params := url.Values{
		"q": {query}, "format": {"jsonv2"}, "limit": {strconv.Itoa(maxPlaces)}, "countrycodes": {"id"},
	}
	found, err := c.ask(ctx, c.search, "text "+query, params, func(body []byte) (answer, error) {
		places, err := decode(body)
		return answer{places: places}, err
	})
	return found.places, err
}

// ask answers one call from the cache, or sends it. key names the question in the cache, and starts with the kind of
// the call, so the key of a point never equals the key of a text. The limit of one call per second and the cache are
// the same for each call.
func (c *Client) ask(
	ctx context.Context, endpoint *url.URL, key string, params url.Values, read func([]byte) (answer, error),
) (answer, error) {
	if endpoint == nil {
		return answer{}, ErrUnavailable
	}
	if found, ok := c.cache.get(key); ok {
		return found, nil
	}
	if err := c.limiter.Allow(ctx, c.limiter.NewKey("geocode"), 1, time.Second); err != nil {
		return answer{}, err
	}
	body, err := c.call(ctx, *endpoint, params)
	var found answer
	if err == nil {
		found, err = read(body)
	}
	if err != nil {
		if ctx.Err() != nil {
			return answer{}, fmt.Errorf("address service: %w", ctx.Err())
		}
		slog.ErrorContext(ctx, "address search failed", "request_id", apierror.RequestID(ctx), "cause", cause(err))
		return answer{}, ErrUnavailable
	}
	c.cache.put(key, found)
	return found, nil
}

// call sends one GET and returns the body of a 200 answer of at most maxBody bytes.
func (c *Client) call(ctx context.Context, target url.URL, params url.Values) ([]byte, error) {
	target.RawQuery = params.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", c.userAgent)
	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }() // the data is read
	if response.StatusCode != http.StatusOK {
		return nil, reason("status " + strconv.Itoa(response.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxBody {
		return nil, reason("answer too large")
	}
	return body, nil
}

// decode keeps the results with a usable name and a coordinate inside its range (C04, S23).
func decode(body []byte) ([]Place, error) {
	var results []struct {
		Lat         string `json:"lat"`
		Lon         string `json:"lon"`
		DisplayName string `json:"display_name"`
	}
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, reason("answer not readable")
	}
	places := make([]Place, 0, maxPlaces)
	for _, result := range results {
		latitude, okLatitude := coordinate(result.Lat, 90)
		longitude, okLongitude := coordinate(result.Lon, 180)
		if okLatitude && okLongitude && usableLabel(result.DisplayName) {
			places = append(places, Place{Label: result.DisplayName, Latitude: latitude, Longitude: longitude})
		}
		if len(places) == maxPlaces {
			break
		}
	}
	return slices.Clip(places), nil
}

// usableLabel says that a person can save the text as an address (S23).
func usableLabel(label string) bool {
	return label != "" && utf8.RuneCountInString(label) <= maxLabel && !strings.ContainsFunc(label, unicode.IsControl)
}

func coordinate(text string, limit float64) (float64, bool) {
	value, err := strconv.ParseFloat(text, 64)
	// A comparison with NaN is false, so a text such as "NaN" is refused here.
	return value, err == nil && math.Abs(value) <= limit
}
