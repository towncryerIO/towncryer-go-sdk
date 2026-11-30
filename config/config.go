package config

import (
	"net/http"
	"os"
	"time"
)

const (
	envApiKey         = "TOWNCRYER_API_KEY"
	envApiSecret      = "TOWNCRYER_API_SECRET"
	envBaseUrl        = "TOWNCRYER_BASE_URL"
	envAccessToken    = "TOWNCRYER_ACCESS_TOKEN"
	envOrganisationId = "TOWNCRYER_ORGANISATION_ID"
)

// Configuration holds the settings needed to connect to the Towncryer API.
//
// ApiKey, ApiSecret, and BaseUrl fall back to the TOWNCRYER_API_KEY,
// TOWNCRYER_API_SECRET, and TOWNCRYER_BASE_URL environment variables
// respectively whenever left blank, so a zero-value Configuration can be
// used in env-var-driven (12-factor-style) deployments.
//
// Timeout, MaxRetries, and RetryDelay are optional. When left at their zero
// value, the SDK applies its own defaults (see apis.DefaultTimeout,
// apis.DefaultMaxRetries, apis.DefaultRetryDelay) so requests never hang
// indefinitely and retry behavior is predictable out of the box.
//
// HTTPClient, if set, is used for all outgoing requests instead of
// http.DefaultClient. This allows consumers to inject a custom transport,
// e.g. for proxies in production or mock transports in tests.
//
// EnableRetriesForNonIdempotentRequests controls whether the retry transport is
// applied to send/publish endpoints (Events.PublishEvent, Messages.SendMessage,
// Messages.SendBulkMessages) that are not naturally idempotent. Because the
// Towncryer API does not yet support idempotency keys, a retried request that
// reached the server before timing out can cause a duplicate event/message with
// no way for the server to dedupe it. Retries for these endpoints are therefore
// opt-in and default to false; enable this only if your application can
// tolerate occasional duplicate sends.
type Configuration struct {
	ApiKey    string
	ApiSecret string
	BaseUrl   string

	// AccessToken and OrganisationId allow callers to use a pre-minted Bearer
	// token instead of exchanging an API key and secret for one.
	AccessToken    string
	OrganisationId string

	// Timeout bounds how long a single request (including retries) may take.
	Timeout time.Duration

	// MaxRetries is the number of times a request is retried after a
	// retryable failure (network error or retryable status code).
	MaxRetries int

	// RetryDelay is the fixed delay between retry attempts.
	RetryDelay time.Duration

	// HTTPClient optionally supplies the client (and its Transport) used for requests.
	HTTPClient *http.Client

	// EnableRetriesForNonIdempotentRequests opts send/publish endpoints in to retries.
	EnableRetriesForNonIdempotentRequests bool
}

// WithEnvDefaults returns a copy of cfg with any blank ApiKey, ApiSecret,
// or BaseUrl fields filled in from the TOWNCRYER_API_KEY,
// TOWNCRYER_API_SECRET, and TOWNCRYER_BASE_URL environment variables.
func (cfg Configuration) WithEnvDefaults() Configuration {
	if cfg.ApiKey == "" {
		cfg.ApiKey = os.Getenv(envApiKey)
	}
	if cfg.ApiSecret == "" {
		cfg.ApiSecret = os.Getenv(envApiSecret)
	}
	if cfg.BaseUrl == "" {
		cfg.BaseUrl = os.Getenv(envBaseUrl)
	}
	if cfg.AccessToken == "" {
		cfg.AccessToken = os.Getenv(envAccessToken)
	}
	if cfg.OrganisationId == "" {
		cfg.OrganisationId = os.Getenv(envOrganisationId)
	}
	return cfg
}
