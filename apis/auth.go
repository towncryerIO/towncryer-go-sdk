package apis

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/towncryerIO/towncryer-go-sdk/config"
)

const defaultAuthorizedTokenLifetime = 5 * time.Minute

type authorizeRequest struct {
	APIKey    string `json:"apiKey"`
	SecretKey string `json:"secretKey"`
}

type authorizeResponse struct {
	AccessToken    string          `json:"accessToken"`
	RefreshToken   string          `json:"refreshToken"`
	ExpiresAt      json.RawMessage `json:"expiresAt"`
	OrganisationID string          `json:"organisationId"`
	OrganizationID string          `json:"organizationId"`
}

type authenticationTransport struct {
	baseTransport http.RoundTripper
	transport     http.RoundTripper
	config        *config.Configuration
	timeout       time.Duration

	mu        sync.Mutex
	token     string
	expiresAt time.Time
}

// AuthenticationTransport adds the current authentication scheme to requests.
// A pre-minted AccessToken is used directly. API key credentials are exchanged
// lazily and cached until their reported expiry.
func AuthenticationTransport(
	transport http.RoundTripper,
	baseTransport http.RoundTripper,
	cfg *config.Configuration,
	timeout time.Duration,
) http.RoundTripper {
	if baseTransport == nil {
		baseTransport = http.DefaultTransport
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	auth := &authenticationTransport{
		baseTransport: baseTransport,
		transport:     transport,
		config:        cfg,
		timeout:       timeout,
	}
	if cfg.AccessToken != "" {
		auth.token = cfg.AccessToken
		auth.expiresAt = time.Now().Add(defaultAuthorizedTokenLifetime)
	}

	return http.RoundTripper(requestsRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		if cfg.AccessToken != "" {
			return auth.roundTripWithBearer(req, cfg.AccessToken)
		}

		token, organisationID, supported, err := auth.authorizedToken(req.Context())
		if err != nil {
			return nil, err
		}
		if supported {
			return auth.roundTripWithBearer(req, token, organisationID)
		}

		cloned := req.Clone(req.Context())
		cloned.Header = req.Header.Clone()
		cloned.Header.Set(APIHeaderKey, cfg.ApiKey)
		cloned.Header.Set(APIHeaderSecretKey, cfg.ApiSecret)
		return transport.RoundTrip(cloned)
	}))
}

type requestsRoundTripFunc func(*http.Request) (*http.Response, error)

func (f requestsRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func (a *authenticationTransport) roundTripWithBearer(
	req *http.Request,
	token string,
	organisationID ...string,
) (*http.Response, error) {
	cloned := req.Clone(req.Context())
	cloned.Header = req.Header.Clone()
	cloned.Header.Set(AuthorizationHeader, "Bearer "+token)

	tenantID := a.config.OrganisationId
	if len(organisationID) > 0 && organisationID[0] != "" {
		tenantID = organisationID[0]
	}
	if tenantID != "" {
		cloned.Header.Set(APITenantHeader, tenantID)
	}
	cloned.Header.Del(APIHeaderKey)
	cloned.Header.Del(APIHeaderSecretKey)
	return a.transport.RoundTrip(cloned)
}

func (a *authenticationTransport) authorizedToken(ctx context.Context) (string, string, bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.token != "" && time.Now().Before(a.expiresAt) {
		organisationID := a.config.OrganisationId
		return a.token, organisationID, true, nil
	}

	token, organisationID, supported, err := a.exchange(ctx)
	if err != nil {
		return "", "", false, err
	}
	if !supported {
		return "", "", false, nil
	}

	a.token = token
	if organisationID == "" {
		organisationID = a.config.OrganisationId
	}
	return token, organisationID, true, nil
}

func (a *authenticationTransport) exchange(ctx context.Context) (string, string, bool, error) {
	body, err := json.Marshal(authorizeRequest{
		APIKey:    a.config.ApiKey,
		SecretKey: a.config.ApiSecret,
	})
	if err != nil {
		return "", "", false, err
	}

	url := strings.TrimRight(a.config.BaseUrl, "/") + "/auth/authorize"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", "", false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Transport: a.baseTransport,
		Timeout:   a.timeout,
	}
	res, err := client.Do(req)
	if err != nil {
		return "", "", false, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusMethodNotAllowed {
		return "", "", false, nil
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", "", false, apiErrorValidator(res)
	}

	decodedBody, err := io.ReadAll(res.Body)
	if err != nil {
		return "", "", false, err
	}
	var decoded authorizeResponse
	if err := json.Unmarshal(decodedBody, &decoded); err != nil {
		return "", "", false, err
	}
	if decoded.AccessToken == "" {
		return "", "", false, nil
	}

	a.expiresAt = parseExpiresAt(decoded.ExpiresAt)
	organisationID := decoded.OrganisationID
	if organisationID == "" {
		organisationID = decoded.OrganizationID
	}
	return decoded.AccessToken, organisationID, true, nil
}

func parseExpiresAt(raw json.RawMessage) time.Time {
	if len(raw) == 0 {
		return time.Now().Add(defaultAuthorizedTokenLifetime)
	}

	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		if parsed, err := time.Parse(time.RFC3339, text); err == nil {
			return parsed.Add(-30 * time.Second)
		}
		if unix, err := strconv.ParseInt(text, 10, 64); err == nil {
			return unixTime(unix)
		}
	}

	var unix float64
	if err := json.Unmarshal(raw, &unix); err == nil {
		return unixTime(int64(unix))
	}
	return time.Now().Add(defaultAuthorizedTokenLifetime)
}

func unixTime(value int64) time.Time {
	if value > 1e12 {
		return time.UnixMilli(value).Add(-30 * time.Second)
	}
	return time.Unix(value, 0).Add(-30 * time.Second)
}
