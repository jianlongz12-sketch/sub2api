//go:build unit

package handler

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestSuperAdminOnlyInOwnerResponses(t *testing.T) {
	require.Nil(t, selfUserFromService(nil))
	for _, tc := range []struct {
		id    int64
		role  string
		owner bool
	}{
		{1, service.RoleAdmin, true},
		{2, service.RoleAdmin, false},
		{1, service.RoleUser, false},
		{2, "super_admin", false},
	} {
		u := &service.User{ID: tc.id, Role: tc.role}
		require.Equal(t, tc.owner, u.IsSuperAdmin())
		for _, response := range []any{
			selfUserFromService(u),
			userProfileResponseFromService(u, service.UserIdentitySummarySet{}),
		} {
			body, err := json.Marshal(response)
			require.NoError(t, err)
			var data map[string]any
			require.NoError(t, json.Unmarshal(body, &data))
			require.Equal(t, tc.role, data["role"])
			require.Equal(t, float64(tc.id), data["id"])
			if tc.owner {
				require.Equal(t, true, data["is_super_admin"])
			} else {
				require.NotContains(t, data, "is_super_admin")
			}
		}
		for _, other := range []any{dto.UserFromService(u), dto.UserFromServiceAdmin(u)} {
			body, err := json.Marshal(other)
			require.NoError(t, err)
			require.NotContains(t, string(body), "is_super_admin")
		}
	}
}
