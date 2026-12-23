package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSuperAdminCannotBeTargetedByAssignment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	subscriptions := &SubscriptionHandler{}
	for _, tc := range []struct {
		handler gin.HandlerFunc
		body    string
	}{
		{subscriptions.Assign, `{"user_id":1,"group_id":2}`},
		{subscriptions.BulkAssign, `{"user_ids":[2,1],"group_id":2}`},
		{newCreateAndRedeemHandler().CreateAndRedeem, `{"user_id":1,"code":"test-credit","value":10}`},
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
		tc.handler(c)
		require.Equal(t, http.StatusNotFound, w.Code, w.Body.String())
		require.NotContains(t, w.Body.String(), "super_admin")
	}
}
