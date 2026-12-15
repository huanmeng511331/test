package todo

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func signedRequest(secret string, now time.Time, userID, tenantID, permissions string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/api/todo/create", nil)
	timestamp := strconv.FormatInt(now.Unix(), 10)
	req.Header.Set(HeaderUserID, userID)
	req.Header.Set(HeaderTenantID, tenantID)
	req.Header.Set(HeaderPermissions, permissions)
	req.Header.Set(HeaderAuthTimestamp, timestamp)
	req.Header.Set(HeaderAuthSignature, gatewaySignature([]byte(secret), userID, tenantID, permissions, timestamp))
	return req
}

func TestGatewayAuthenticator_should_parseContext_when_signatureValid(t *testing.T) {
	// Arrange
	now := time.Unix(1700000000, 0)
	auth := NewGatewayAuthenticator("test-secret")
	auth.now = func() time.Time { return now }
	req := signedRequest("test-secret", now, "2001", "1001", "todo:create,other")

	// Act
	ctx, ok := auth.Authenticate(req)

	// Assert
	if !ok {
		t.Fatal("expected valid signature to be accepted")
	}
	if ctx.UserID != 2001 || ctx.TenantID != 1001 {
		t.Fatalf("unexpected auth context: %+v", ctx)
	}
	if !ctx.HasPermission(PermissionTodoCreate) {
		t.Fatalf("expected todo:create permission, got %v", ctx.Permissions)
	}
}

func TestGatewayAuthenticator_should_reject_when_signatureForged(t *testing.T) {
	// Arrange
	now := time.Unix(1700000000, 0)
	auth := NewGatewayAuthenticator("test-secret")
	auth.now = func() time.Time { return now }
	req := signedRequest("test-secret", now, "2001", "1001", PermissionTodoCreate)
	req.Header.Set(HeaderUserID, "9999")

	// Act
	_, ok := auth.Authenticate(req)

	// Assert
	if ok {
		t.Fatal("expected tampered user id to be rejected")
	}
}

func TestGatewayAuthenticator_should_reject_when_timestampExpired(t *testing.T) {
	// Arrange
	now := time.Unix(1700000000, 0)
	auth := NewGatewayAuthenticator("test-secret")
	auth.now = func() time.Time { return now.Add(10 * time.Minute) }
	req := signedRequest("test-secret", now, "2001", "1001", PermissionTodoCreate)

	// Act
	_, ok := auth.Authenticate(req)

	// Assert
	if ok {
		t.Fatal("expected expired timestamp to be rejected")
	}
}

func TestGatewayAuthenticator_should_rejectAll_when_secretEmpty(t *testing.T) {
	// Arrange
	now := time.Unix(1700000000, 0)
	auth := NewGatewayAuthenticator("")
	req := signedRequest("", now, "2001", "1001", PermissionTodoCreate)

	// Act
	_, ok := auth.Authenticate(req)

	// Assert
	if ok {
		t.Fatal("expected empty secret to reject all requests")
	}
}

func TestFeatureGate_should_filterByTenantTail_when_tailsConfigured(t *testing.T) {
	// Arrange
	gate := NewFeatureGate(true, []int{1})

	// Act & Assert
	if !gate.Allowed(AuthContext{TenantID: 1001}) {
		t.Fatal("expected tenant tail 1 to be allowed")
	}
	if gate.Allowed(AuthContext{TenantID: 1002}) {
		t.Fatal("expected tenant tail 2 to be rejected")
	}
}

func TestParseTenantTails_should_returnError_when_valueOutOfRange(t *testing.T) {
	// Act
	_, err := ParseTenantTails("1,10")

	// Assert
	if err == nil {
		t.Fatal("expected error for out-of-range tenant tail")
	}
}
