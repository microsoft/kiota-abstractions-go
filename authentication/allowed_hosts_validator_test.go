package authentication

import (
	u "net/url"
	"testing"

	assert "github.com/stretchr/testify/assert"
)

func TestItValidatesHostsUseNewAllowedHostsValidator(t *testing.T) {
	validator := NewAllowedHostsValidator([]string{"graph.microsoft.com"})
	url, err := u.Parse("https://graph.microsoft.com/v1.0/me")
	assert.Nil(t, err)
	assert.True(t, validator.IsUrlHostValid(url))
}

func TestItValidatesSubdomainMatchingAllowedSuffix(t *testing.T) {
	validator := NewAllowedHostsValidator([]string{".fabric.microsoft.com"})
	url, err := u.Parse("https://abc.123.graphql.fabric.microsoft.com/path")
	assert.Nil(t, err)
	assert.True(t, validator.IsUrlHostValid(url))
}

func TestItRejectsBareDomainWhenAllowedAsSuffix(t *testing.T) {
	validator := NewAllowedHostsValidator([]string{".fabric.microsoft.com"})
	url, err := u.Parse("https://fabric.microsoft.com/path")
	assert.Nil(t, err)
	assert.False(t, validator.IsUrlHostValid(url))
}

func TestItValidatesSuffixHostCaseInsensitively(t *testing.T) {
	validator := NewAllowedHostsValidator([]string{".Fabric.Microsoft.COM"})
	url, err := u.Parse("https://ABC.z2c.graphql.fabric.microsoft.com/path")
	assert.Nil(t, err)
	assert.True(t, validator.IsUrlHostValid(url))
}

func TestItAllowsMultipleValidHostsWithSuffixes(t *testing.T) {
	validator := NewAllowedHostsValidator([]string{"example.com", "api.example.com", ".fabric.microsoft.com"})
	testCases := []struct {
		url      string
		expected bool
	}{
		{"https://example.com/path", true},
		{"https://api.example.com/path", true},
		{"https://other.com/path", false},
		{"https://abc.123.graphql.fabric.microsoft.com/path", true},
	}

	for _, testCase := range testCases {
		url, err := u.Parse(testCase.url)
		assert.Nil(t, err)
		assert.Equal(t, testCase.expected, validator.IsUrlHostValid(url))
	}
}

func TestItAllowsSuffixBasedHostsAfterUpdate(t *testing.T) {
	validator := NewAllowedHostsValidator([]string{"example.com"})
	validator.SetAllowedHosts([]string{".fabric.microsoft.com"})
	url, err := u.Parse("https://abc.123.graphql.fabric.microsoft.com/path")
	assert.Nil(t, err)
	assert.True(t, validator.IsUrlHostValid(url))
}

func TestItValidatesHostsUseNewAllowedHostsValidatorErrorCheck(t *testing.T) {
	validator, err := NewAllowedHostsValidatorErrorCheck([]string{"http://graph.microsoft.com"})
	assert.EqualValues(t, ErrInvalidHostPrefix, err)
	assert.Nil(t, validator)
}

func TestItOnlyAcceptsTheExactAllowedAsciiHost(t *testing.T) {
	validator := NewAllowedHostsValidator([]string{"graph.microsoft.com"})
	testCases := []struct {
		name     string
		url      string
		expected bool
	}{
		{
			name:     "a non-ascii variant of the allowed host is rejected",
			url:      "https://graph.m\u0130crosoft.com/v1.0/me",
			expected: false,
		},
		{
			name:     "an encoded variant of the allowed host is rejected",
			url:      "https://graph.xn--mcrosoft-kkb.com/v1.0/me",
			expected: false,
		},
		{
			name:     "the exact allowed host is accepted",
			url:      "https://graph.microsoft.com/v1.0/me",
			expected: true,
		},
		{
			name:     "an untrusted host is rejected",
			url:      "https://attacker.invalid/v1.0/me",
			expected: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			url, err := u.Parse(testCase.url)
			assert.Nil(t, err)
			assert.Equal(t, testCase.expected, validator.IsUrlHostValid(url))
		})
	}
}
func TestAllowedHostsValidatorNilReceiverAndWhitespaceTrimming(t *testing.T) {
	var nilValidator *AllowedHostsValidator
	assert.Empty(t, nilValidator.GetAllowedHosts())
	nilValidator.SetAllowedHosts([]string{"graph.microsoft.com"})
	assert.Error(t, nilValidator.SetAllowedHostsErrorCheck([]string{"graph.microsoft.com"}))
	uri, err := u.Parse("https://graph.microsoft.com")
	assert.Nil(t, err)
	assert.False(t, nilValidator.IsUrlHostValid(uri))

	validator, err := NewAllowedHostsValidatorErrorCheck([]string{"  graph.microsoft.com  ", "  login.microsoftonline.com  "})
	assert.Nil(t, err)
	assert.True(t, validator.IsUrlHostValid(uri))
	loginUri, err := u.Parse("https://login.microsoftonline.com")
	assert.Nil(t, err)
	assert.True(t, validator.IsUrlHostValid(loginUri))
}
func TestAllowedHostsValidatorBlankOnlyListRemainsRestrictive(t *testing.T) {
	uri, err := u.Parse("https://graph.microsoft.com")
	assert.Nil(t, err)

	// Genuinely empty allowlist allows all hosts
	emptyValidator := NewAllowedHostsValidator([]string{})
	assert.True(t, emptyValidator.IsUrlHostValid(uri))

	// Blank-only allowlist via SetAllowedHosts must remain restrictive
	blankValidator := NewAllowedHostsValidator([]string{"", "   "})
	assert.False(t, blankValidator.IsUrlHostValid(uri))

	// Blank-only allowlist via SetAllowedHostsErrorCheck must remain restrictive
	blankErrValidator, err := NewAllowedHostsValidatorErrorCheck([]string{"", "   "})
	assert.Nil(t, err)
	assert.False(t, blankErrValidator.IsUrlHostValid(uri))

	// Non-blank hosts with surrounding whitespace are correctly trimmed and matched
	trimmedValidator, err := NewAllowedHostsValidatorErrorCheck([]string{"  graph.microsoft.com  "})
	assert.Nil(t, err)
	assert.True(t, trimmedValidator.IsUrlHostValid(uri))
}

func TestAllowedHostsValidatorBareDotDoesNotMatchTrailingDotHost(t *testing.T) {
	validator, err := NewAllowedHostsValidatorErrorCheck([]string{"."})
	assert.Nil(t, err)

	uri, err := u.Parse("https://example.com.")
	assert.Nil(t, err)
	assert.False(t, validator.IsUrlHostValid(uri))
}
