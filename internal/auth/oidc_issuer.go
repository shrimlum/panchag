package auth

import "strings"

// issuerMatches treats a trailing slash as insignificant. Some issuers publish
// iss with a trailing slash, while the configured issuer is stored without one.
func issuerMatches(tokenIssuer, configured string) bool {
	tokenIssuer = strings.TrimRight(strings.TrimSpace(tokenIssuer), "/")
	configured = strings.TrimRight(strings.TrimSpace(configured), "/")
	return tokenIssuer != "" && tokenIssuer == configured
}
