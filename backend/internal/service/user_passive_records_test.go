package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserPassiveHTTPRecordDoesNotInventDisposition(t *testing.T) {
	local := UserPassiveHTTPRecord(404, false, false)
	require.Equal(t, "本地拦截", local.Event)
	upstream := UserPassiveHTTPRecord(503, true, false)
	require.NotContains(t, upstream.Detail, "已暂停")
	recovered := UserPassiveHTTPRecord(403, true, true)
	require.Equal(t, "已恢复响应", recovered.Event)
	encoded, err := json.Marshal(recovered)
	require.NoError(t, err)
	for _, secret := range []string{"account", "upstream", "user_id", "api_key"} {
		require.NotContains(t, string(encoded), secret)
	}
}
