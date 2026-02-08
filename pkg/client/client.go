package client

import (
	"context"
	"strings"

	"github.com/conductorone/baton-sdk/pkg/uhttp"
	"github.com/grpc-ecosystem/go-grpc-middleware/logging/zap/ctxzap"
)

const DefaultBaseURL = "https://sentry.io/api/0/"

type Client struct {
	*uhttp.BaseHttpClient
	baseURL string
}

func New(ctx context.Context, apiToken string, baseURL string) (*Client, error) {
	httpClient, err := uhttp.NewBearerAuth(apiToken).GetClient(ctx, uhttp.WithLogger(true, ctxzap.Extract(ctx)))
	if err != nil {
		return nil, err
	}

	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	// Ensure baseURL ends with /
	if !strings.HasSuffix(baseURL, "/") {
		baseURL = baseURL + "/"
	}

	return &Client{
		BaseHttpClient: uhttp.NewBaseHttpClient(httpClient),
		baseURL:        baseURL,
	}, nil
}
