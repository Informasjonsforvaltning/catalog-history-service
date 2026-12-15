package test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Informasjonsforvaltning/catalog-history-service/config"
	"github.com/stretchr/testify/assert"
)

func getUpdatesWithToken(token string) int {
	router := config.SetupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/111222333/123456789/updates", nil)
	req.Header.Set("Authorization", token)
	router.ServeHTTP(w, req)

	return w.Code
}

func TestGetForbiddenWhenIssuerIsWrong(t *testing.T) {
	jwt := CreateMockJwtWithIssuer(time.Now().Add(time.Hour).Unix(), &TestValues.SysAdminAuth, &TestValues.Audience, "https://other.example/realms/fdk")

	assert.Equal(t, http.StatusForbidden, getUpdatesWithToken(*jwt))
}

func TestGetForbiddenWhenAuthorityOnlyPartlyMatches(t *testing.T) {
	auth := "organization:111222333:readonly,xorganization:111222333:read"
	jwt := CreateMockJwt(time.Now().Add(time.Hour).Unix(), &auth, &TestValues.Audience)

	assert.Equal(t, http.StatusForbidden, getUpdatesWithToken(*jwt))
}

func TestGetAllowedWhenAuthorityIsOneOfSeveral(t *testing.T) {
	auth := OrgAdminAuth("999888777") + "," + OrgReadAuth("111222333")
	jwt := CreateMockJwt(time.Now().Add(time.Hour).Unix(), &auth, &TestValues.Audience)

	assert.Equal(t, http.StatusOK, getUpdatesWithToken(*jwt))
}
