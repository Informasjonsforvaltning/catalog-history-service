package security

import (
	"context"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Nerzal/gocloak/v13"
	"github.com/gin-gonic/gin"

	"github.com/Informasjonsforvaltning/catalog-history-service/config/env"
)

func respondWithError(c *gin.Context, code int, message interface{}) {
	c.AbortWithStatusJSON(code, gin.H{"error": message})
}

// Shared so that gocloak's JWKS cache is reused between requests.
var keycloakClient atomic.Pointer[gocloak.GoCloak]

func decodeAccessToken(ctx context.Context, token string) (*jwt.MapClaims, error) {
	client := keycloakClient.Load()
	if client == nil {
		client = gocloak.NewClient(env.KeycloakHost())
		keycloakClient.Store(client)
	}
	_, claims, err := client.DecodeAccessToken(ctx, token, "fdk")
	if err != nil && strings.Contains(err.Error(), "cannot find a key") {
		// The signing key may be newer than the cached JWKS: fetch it again.
		client = gocloak.NewClient(env.KeycloakHost())
		keycloakClient.Store(client)
		_, claims, err = client.DecodeAccessToken(ctx, token, "fdk")
	}
	return claims, err
}

func validateTokenAndParseAuthorities(token string) (string, int) {
	claims, err := decodeAccessToken(context.Background(), token)

	authorities := ""
	errStatus := http.StatusOK

	if err != nil {
		errStatus = http.StatusUnauthorized
	} else if claims == nil {
		errStatus = http.StatusForbidden
	} else {
		var v = jwt.NewValidator(
			jwt.WithLeeway(5*time.Second),
			jwt.WithAudience(env.SecurityValues.TokenAudience),
			jwt.WithIssuer(env.KeycloakHost()+"/realms/fdk"),
		)
		validError := v.Validate(claims)
		if validError != nil {
			errStatus = http.StatusForbidden
		}

		if authClaim, ok := (*claims)["authorities"].(string); ok {
			authorities = authClaim
		}
	}

	return authorities, errStatus
}

func hasAuthority(authorities string, authority string) bool {
	for _, a := range strings.Split(authorities, ",") {
		if strings.TrimSpace(a) == authority {
			return true
		}
	}
	return false
}

func hasOrganizationWriteRole(authorities string, org string) bool {
	sysAdminAuth := env.SecurityValues.SysAdminAuth
	orgAdminAuth := fmt.Sprintf("%s:%s:%s", env.SecurityValues.OrgType, org, env.SecurityValues.AdminPermission)
	orgWriteAuth := fmt.Sprintf("%s:%s:%s", env.SecurityValues.OrgType, org, env.SecurityValues.WritePermission)
	return hasAuthority(authorities, sysAdminAuth) ||
		hasAuthority(authorities, orgAdminAuth) ||
		hasAuthority(authorities, orgWriteAuth)
}

func hasOrganizationReadRole(authorities string, org string) bool {
	orgReadAuth := fmt.Sprintf("%s:%s:%s", env.SecurityValues.OrgType, org, env.SecurityValues.ReadPermission)
	return hasOrganizationWriteRole(authorities, org) || hasAuthority(authorities, orgReadAuth)
}

func RequireWriteAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorities, status := validateTokenAndParseAuthorities(c.GetHeader("Authorization"))

		if status != http.StatusOK {
			respondWithError(c, status, http.StatusText(status))
		} else if !hasOrganizationWriteRole(authorities, c.Param("catalogId")) {
			respondWithError(c, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		}

		c.Next()
	}
}

func RequireReadAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorities, status := validateTokenAndParseAuthorities(c.GetHeader("Authorization"))

		if status != http.StatusOK {
			respondWithError(c, status, http.StatusText(status))
		} else if !hasOrganizationReadRole(authorities, c.Param("catalogId")) {
			respondWithError(c, http.StatusForbidden, http.StatusText(http.StatusForbidden))
		}

		c.Next()
	}
}
