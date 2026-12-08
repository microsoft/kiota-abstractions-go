package authentication

import (
	"context"
	u "net/url"
	"testing"

	abs "github.com/microsoft/kiota-abstractions-go"
	assert "github.com/stretchr/testify/assert"
)

type MockAccessTokenProvider struct {
}

func (m *MockAccessTokenProvider) GetAuthorizationToken(ctx context.Context, url *u.URL, additionalAuthenticationContext map[string]interface{}) (string, error) {
	return "", nil
}
func (m *MockAccessTokenProvider) GetAllowedHostsValidator() *AllowedHostsValidator {
	return nil
}
func TestBaseBearerProviderHonoursInterface(t *testing.T) {
	mockToken := &MockAccessTokenProvider{}
	instance := NewBaseBearerTokenAuthenticationProvider(mockToken)
	assert.Implements(t, (*AuthenticationProvider)(nil), instance)
}
func TestBaseBearerProviderNilGuards(t *testing.T) {
	var nilProvider *BaseBearerTokenAuthenticationProvider
	assert.Nil(t, nilProvider.GetAuthorizationTokenProvider())
	err := nilProvider.AuthenticateRequest(context.Background(), nil, nil)
	assert.Error(t, err)
}

type contextCheckingTokenProvider struct {
	receivedNonNilCtx bool
}

func (m *contextCheckingTokenProvider) GetAuthorizationToken(ctx context.Context, url *u.URL, additionalAuthenticationContext map[string]interface{}) (string, error) {
	m.receivedNonNilCtx = ctx != nil
	return "token-123", nil
}

func (m *contextCheckingTokenProvider) GetAllowedHostsValidator() *AllowedHostsValidator {
	return nil
}

func TestBaseBearerProviderTypedNilTokenProviderAndNilContext(t *testing.T) {
	var typedNil *MockAccessTokenProvider
	provider := NewBaseBearerTokenAuthenticationProvider(typedNil)
	assert.Nil(t, provider.GetAuthorizationTokenProvider())

	req := abs.NewRequestInformation()
	req.UrlTemplate = "https://graph.microsoft.com/v1.0/me"
	err := provider.AuthenticateRequest(context.Background(), req, nil)
	assert.Error(t, err)

	ctxProvider := &contextCheckingTokenProvider{}
	validProvider := NewBaseBearerTokenAuthenticationProvider(ctxProvider)
	err = validProvider.AuthenticateRequest(nil, req, nil)
	assert.Nil(t, err)
	assert.True(t, ctxProvider.receivedNonNilCtx)
	assert.Equal(t, []string{"Bearer token-123"}, req.Headers.Get(authorizationHeader))
}
