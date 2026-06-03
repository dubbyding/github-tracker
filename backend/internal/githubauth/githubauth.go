// Package githubauth performs the GitHub OAuth code exchange and fetches the
// authenticated user's identity.
package githubauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
	ghendpoint "golang.org/x/oauth2/github"

	"github.com/xuno/github-tracker/backend/internal/tenancy"
)

// Provider exchanges an OAuth code for a GitHub identity.
type Provider interface {
	AuthCodeURL(state string) string
	Exchange(ctx context.Context, code string) (tenancy.GitHubIdentity, error)
}

// OAuth is the real GitHub OAuth provider.
type OAuth struct {
	cfg     *oauth2.Config
	apiBase string
}

// Option overrides OAuth defaults (used in tests).
type Option func(*OAuth)

// WithEndpoint overrides the OAuth + API endpoints (for testing against a fake).
func WithEndpoint(authURL, tokenURL, apiBase string) Option {
	return func(o *OAuth) {
		o.cfg.Endpoint = oauth2.Endpoint{AuthURL: authURL, TokenURL: tokenURL}
		o.apiBase = apiBase
	}
}

// New builds a GitHub OAuth provider.
func New(clientID, clientSecret, redirectURL string, opts ...Option) *OAuth {
	o := &OAuth{
		cfg: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     ghendpoint.Endpoint,
			Scopes:       []string{"read:user", "user:email"},
		},
		apiBase: "https://api.github.com",
	}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

// AuthCodeURL returns the GitHub authorize URL carrying state.
func (o *OAuth) AuthCodeURL(state string) string {
	return o.cfg.AuthCodeURL(state)
}

// Exchange swaps an OAuth code for the authenticated GitHub identity.
func (o *OAuth) Exchange(ctx context.Context, code string) (tenancy.GitHubIdentity, error) {
	tok, err := o.cfg.Exchange(ctx, code)
	if err != nil {
		return tenancy.GitHubIdentity{}, fmt.Errorf("githubauth: exchange: %w", err)
	}
	client := o.cfg.Client(ctx, tok)

	var gu struct {
		ID        int64  `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := getJSON(ctx, client, o.apiBase+"/user", &gu); err != nil {
		return tenancy.GitHubIdentity{}, fmt.Errorf("githubauth: fetch user: %w", err)
	}

	email := gu.Email
	if email == "" {
		email = primaryEmail(ctx, client, o.apiBase) // best-effort
	}

	return tenancy.GitHubIdentity{
		ID:        gu.ID,
		Login:     gu.Login,
		Name:      gu.Name,
		Email:     email,
		AvatarURL: gu.AvatarURL,
	}, nil
}

// primaryEmail fetches the user's primary verified email, or "" on any problem.
func primaryEmail(ctx context.Context, client *http.Client, apiBase string) string {
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := getJSON(ctx, client, apiBase+"/user/emails", &emails); err != nil {
		return ""
	}
	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email
		}
	}
	return ""
}

func getJSON(ctx context.Context, client *http.Client, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("github API %s: status %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
