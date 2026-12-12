//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func smtpSaveEndpoints(count int) []dto.CustomEndpoint {
	endpoints := make([]dto.CustomEndpoint, count)
	for i := range endpoints {
		endpoints[i] = dto.CustomEndpoint{Name: fmt.Sprintf("Route %d", i), Endpoint: fmt.Sprintf("https://api%d.example.com", i)}
	}
	return endpoints
}

func TestUpdateSettingsSMTPSavePreservesLegacyEndpoints(t *testing.T) {
	for _, fullPayload := range []bool{false, true} {
		t.Run(fmt.Sprintf("full_payload_%t", fullPayload), func(t *testing.T) {
			endpoints := smtpSaveEndpoints(16)
			raw, err := json.MarshalIndent(endpoints, "", "  ")
			require.NoError(t, err)
			h, repo := newStepUpSwitchTestHandler(t, map[string]string{
				service.SettingKeyCustomEndpoints: string(raw),
				service.SettingKeySiteName:        "Existing site",
				service.SettingKeySMTPHost:        "smtp.old.example.com",
				service.SettingKeySMTPPassword:    "old-authorization-code",
			})
			body := map[string]any{
				"smtp_host": "smtp.example.com", "smtp_port": 465,
				"smtp_username": "sender@example.com", "smtp_password": "new-authorization-code",
				"smtp_from_email": "sender@example.com", "smtp_use_tls": true,
			}
			if fullPayload {
				body["custom_endpoints"] = endpoints
			}
			rec := doUpdateSettings(t, h, body, nil)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, string(raw), repo.values[service.SettingKeyCustomEndpoints])
			require.Equal(t, "Existing site", repo.values[service.SettingKeySiteName])
			config, err := service.NewEmailService(repo, nil).GetSMTPConfig(context.Background())
			require.NoError(t, err)
			require.Equal(t, "new-authorization-code", config.Password)
			require.Equal(t, "smtp.example.com", config.Host)
			require.Equal(t, "sender@example.com", config.Username)
			require.Equal(t, 465, config.Port)
			require.True(t, config.UseTLS)
		})
	}
}

func TestUpdateSettingsSMTPSaveKeepsOmittedPassword(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeySMTPHost:     "smtp.example.com",
		service.SettingKeySMTPPassword: "saved-authorization-code",
	})
	rec := doUpdateSettings(t, h, map[string]any{"smtp_host": "smtp.example.com", "smtp_from_name": "Updated sender"}, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "saved-authorization-code", repo.values[service.SettingKeySMTPPassword])
}

func TestUpdateSettingsRejectsChangedOverLimitEndpoints(t *testing.T) {
	for _, existingCount := range []int{0, 16} {
		t.Run(fmt.Sprintf("existing_%d", existingCount), func(t *testing.T) {
			stored, err := json.Marshal(smtpSaveEndpoints(existingCount))
			require.NoError(t, err)
			h, repo := newStepUpSwitchTestHandler(t, map[string]string{
				service.SettingKeyCustomEndpoints: string(stored),
				service.SettingKeySMTPPassword:    "saved-authorization-code",
			})
			endpoints := smtpSaveEndpoints(11)
			rec := doUpdateSettings(t, h, map[string]any{"custom_endpoints": endpoints, "smtp_password": "unsaved-code"}, nil)
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Contains(t, rec.Body.String(), "10")
			require.Equal(t, string(stored), repo.values[service.SettingKeyCustomEndpoints])
			require.Equal(t, "saved-authorization-code", repo.values[service.SettingKeySMTPPassword])
		})
	}
}
