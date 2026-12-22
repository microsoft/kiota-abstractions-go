package authentication

import (
	"context"
	"testing"

	abstractions "github.com/microsoft/kiota-abstractions-go"
	assert "github.com/stretchr/testify/assert"
)

func TestItImplementsInterface(t *testing.T) {
	res1, res2 := NewApiKeyAuthenticationProvider("key", "param", HEADER_KEYLOCATION)
	assert.Nil(t, res2)
	assert.NotNil(t, res1)
	res := AuthenticationProvider(res1)
	assert.NotNil(t, res)
}

func TestDefensivePrograming(t *testing.T) {
	res1, res2 := NewApiKeyAuthenticationProvider("", "param", QUERYPARAMETER_KEYLOCATION)
	assert.NotNil(t, res2)
	assert.Nil(t, res1)
	res1, res2 = NewApiKeyAuthenticationProvider("key", "", QUERYPARAMETER_KEYLOCATION)
	assert.NotNil(t, res2)
	assert.Nil(t, res1)

	res1, res2 = NewApiKeyAuthenticationProvider("key", "param", QUERYPARAMETER_KEYLOCATION)
	assert.Nil(t, res2)
	assert.NotNil(t, res1)
	err := res1.AuthenticateRequest(context.Background(), nil, nil)
	assert.NotNil(t, err)
}

func TestItAddsInQueryParameters(t *testing.T) {
	res1, res2 := NewApiKeyAuthenticationProvider("key", "param", QUERYPARAMETER_KEYLOCATION)
	assert.Nil(t, res2)
	assert.NotNil(t, res1)
	request := abstractions.NewRequestInformation()
	request.UrlTemplate = "https://localhost{?param1}"
	err := res1.AuthenticateRequest(context.Background(), request, nil)
	assert.Nil(t, err)
	resultUri, err := request.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "https://localhost?param=key", resultUri.String())
	assert.False(t, request.Headers.ContainsKey("param"))
}

func TestItAddsInQueryParametersWithOtherParameters(t *testing.T) {
	res1, res2 := NewApiKeyAuthenticationProvider("key", "param", QUERYPARAMETER_KEYLOCATION)
	assert.Nil(t, res2)
	assert.NotNil(t, res1)
	request := abstractions.NewRequestInformation()
	request.UrlTemplate = "https://localhost{?param1}"
	request.QueryParameters["param1"] = "value1"
	err := res1.AuthenticateRequest(context.Background(), request, nil)
	assert.Nil(t, err)
	resultUri, err := request.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "https://localhost?param=key&param1=value1", resultUri.String())
	assert.False(t, request.Headers.ContainsKey("param"))
}

func TestItKeepsThePathParametersOfAReusedRequestBuilder(t *testing.T) {
	provider, err := NewApiKeyAuthenticationProvider("key", "param", QUERYPARAMETER_KEYLOCATION)
	assert.Nil(t, err)
	// request builders pass the same map to every request they create
	pathParameters := map[string]string{"user%2Did": "42"}
	for range 2 {
		request := abstractions.NewRequestInformationWithMethodAndUrlTemplateAndPathParameters(abstractions.DELETE, "https://localhost/users/{user%2Did}", pathParameters)
		err = provider.AuthenticateRequest(context.Background(), request, nil)
		assert.Nil(t, err)
		resultUri, err := request.GetUri()
		assert.Nil(t, err)
		assert.Equal(t, "https://localhost/users/42?param=key", resultUri.String())
	}
}

func TestItAddsInHeader(t *testing.T) {
	res1, res2 := NewApiKeyAuthenticationProvider("key", "param", HEADER_KEYLOCATION)
	assert.Nil(t, res2)
	assert.NotNil(t, res1)
	request := abstractions.NewRequestInformation()
	request.UrlTemplate = "https://localhost{?param1}"
	err := res1.AuthenticateRequest(context.Background(), request, nil)
	assert.Nil(t, err)
	resultUri, err := request.GetUri()
	assert.Nil(t, err)
	assert.Equal(t, "https://localhost", resultUri.String())
	assert.Equal(t, "key", request.Headers.Get("param")[0])
}
func TestApiKeyAuthenticationProviderNilGuardsAndUninitializedHeaders(t *testing.T) {
	var nilProvider *ApiKeyAuthenticationProvider
	err := nilProvider.AuthenticateRequest(context.Background(), abstractions.NewRequestInformation(), nil)
	assert.Error(t, err)

	provider, err := NewApiKeyAuthenticationProvider("secret", "X-API-Key", HEADER_KEYLOCATION)
	assert.Nil(t, err)
	err = provider.AuthenticateRequest(context.Background(), nil, nil)
	assert.Error(t, err)

	reqWithoutHeaders := abstractions.NewRequestInformation()
	reqWithoutHeaders.UrlTemplate = "https://localhost"
	reqWithoutHeaders.Headers = nil
	err = provider.AuthenticateRequest(context.Background(), reqWithoutHeaders, nil)
	assert.Nil(t, err)
	assert.NotNil(t, reqWithoutHeaders.Headers)
	assert.Equal(t, "secret", reqWithoutHeaders.Headers.Get("X-API-Key")[0])
}

func TestApiKeyAuthenticationProviderValidationAndNilContext(t *testing.T) {
	_, err := NewApiKeyAuthenticationProvider("secret", "   ", HEADER_KEYLOCATION)
	assert.Error(t, err)

	_, err = NewApiKeyAuthenticationProvider("secret", "X-API-Key", KeyLocation(99))
	assert.Error(t, err)

	provider, err := NewApiKeyAuthenticationProvider("secret", "X-API-Key", HEADER_KEYLOCATION)
	assert.Nil(t, err)

	req := abstractions.NewRequestInformation()
	req.UrlTemplate = "https://localhost"
	assert.NotPanics(t, func() {
		err = provider.AuthenticateRequest(nil, req, nil)
		assert.Nil(t, err)
	})
	assert.Equal(t, "secret", req.Headers.Get("X-API-Key")[0])
}
