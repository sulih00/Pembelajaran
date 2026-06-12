package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	testForeignChildID    = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	testForeignAttemptID  = "cccccccc-cccc-cccc-cccc-cccccccccccc"
	testForeignMediaAsset = "dddddddd-dddd-dddd-dddd-dddddddddddd"
)

func TestProtectedRoutesRequireAuth(t *testing.T) {
	server := NewServer(nil, "test-secret")
	req := httptest.NewRequest(http.MethodGet, "/api/v1/children", nil)
	rec := httptest.NewRecorder()

	server.router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestOwnedChildrenAreScopedToAuthenticatedParent(t *testing.T) {
	server := NewServer(nil, "test-secret")
	token := loginTestParent(t, server)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/children", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	server.router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d with body %s", rec.Code, rec.Body.String())
	}

	var payload struct {
		Children []struct {
			ID string `json:"id"`
		} `json:"children"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(payload.Children) != 2 {
		t.Fatalf("expected 2 owned children, got %d", len(payload.Children))
	}

	for _, child := range payload.Children {
		if child.ID == testForeignChildID {
			t.Fatalf("foreign child leaked into owned children list")
		}
	}
}

func TestForeignChildEndpointsAreDenied(t *testing.T) {
	server := NewServer(nil, "test-secret")
	token := loginTestParent(t, server)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "get child", method: http.MethodGet, path: "/api/v1/children/" + testForeignChildID},
		{name: "list attempts", method: http.MethodGet, path: "/api/v1/children/" + testForeignChildID + "/exercise-attempts"},
		{name: "list media", method: http.MethodGet, path: "/api/v1/children/" + testForeignChildID + "/media"},
		{name: "dashboard summary", method: http.MethodGet, path: "/api/v1/parent-dashboard/summary?child_id=" + testForeignChildID},
		{name: "dashboard activities", method: http.MethodGet, path: "/api/v1/parent-dashboard/activities?child_id=" + testForeignChildID},
		{name: "dashboard recommendations", method: http.MethodGet, path: "/api/v1/parent-dashboard/recommendations?child_id=" + testForeignChildID},
		{
			name:   "create attempt",
			method: http.MethodPost,
			path:   "/api/v1/exercise-attempts",
			body:   `{"child_id":"` + testForeignChildID + `","exercise_id":"ex-trace-a","score":88,"stars_earned":3,"duration_seconds":120,"completed":true}`,
		},
		{
			name:   "complete foreign attempt",
			method: http.MethodPost,
			path:   "/api/v1/exercise-attempts/" + testForeignAttemptID + "/complete",
			body:   `{"score":99,"stars_earned":5,"duration_seconds":100,"completed_at":"2026-06-11T00:00:00Z"}`,
		},
		{name: "get foreign media", method: http.MethodGet, path: "/api/v1/media/" + testForeignMediaAsset},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body *bytes.Reader
			if tc.body == "" {
				body = bytes.NewReader(nil)
			} else {
				body = bytes.NewReader([]byte(tc.body))
			}

			req := httptest.NewRequest(tc.method, tc.path, body)
			req.Header.Set("Authorization", "Bearer "+token)
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()

			server.router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected 404, got %d with body %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestChildCRUDLifecycle(t *testing.T) {
	server := NewServer(nil, "test-secret")
	token := loginTestParent(t, server)

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/children", bytes.NewBufferString(`{"full_name":"Ayu","birth_date":"2022-01-01","learning_level":1}`))
	createReq.Header.Set("Authorization", "Bearer "+token)
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	server.router.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create child 201, got %d with body %s", createRec.Code, createRec.Body.String())
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created child: %v", err)
	}
	if created.ID == "" {
		t.Fatalf("expected child id to be populated")
	}

	updateReq := httptest.NewRequest(http.MethodPatch, "/api/v1/children/"+created.ID, bytes.NewBufferString(`{"full_name":"Ayu Update"}`))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateReq.Header.Set("Content-Type", "application/json")
	updateRec := httptest.NewRecorder()
	server.router.ServeHTTP(updateRec, updateReq)

	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected update child 200, got %d with body %s", updateRec.Code, updateRec.Body.String())
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/v1/children/"+created.ID, nil)
	deleteReq.Header.Set("Authorization", "Bearer "+token)
	deleteRec := httptest.NewRecorder()
	server.router.ServeHTTP(deleteRec, deleteReq)

	if deleteRec.Code != http.StatusNoContent {
		t.Fatalf("expected delete child 204, got %d with body %s", deleteRec.Code, deleteRec.Body.String())
	}
}

func TestAchievementCRUDLifecycle(t *testing.T) {
	server := NewServer(nil, "test-secret")
	token := loginTestParent(t, server)

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/achievements", bytes.NewBufferString(`{"code":"NEW_BADGE","title":"Badge Baru","description":"Tes badge"}`))
	createReq.Header.Set("Authorization", "Bearer "+token)
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	server.router.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected create achievement 201, got %d with body %s", createRec.Code, createRec.Body.String())
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created achievement: %v", err)
	}

	grantReq := httptest.NewRequest(http.MethodPost, "/api/v1/children/22222222-2222-2222-2222-222222222222/achievements/grant", bytes.NewBufferString(`{"achievement_id":"`+created.ID+`"}`))
	grantReq.Header.Set("Authorization", "Bearer "+token)
	grantReq.Header.Set("Content-Type", "application/json")
	grantRec := httptest.NewRecorder()
	server.router.ServeHTTP(grantRec, grantReq)

	if grantRec.Code != http.StatusCreated {
		t.Fatalf("expected grant achievement 201, got %d with body %s", grantRec.Code, grantRec.Body.String())
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/v1/achievements/"+created.ID, nil)
	deleteReq.Header.Set("Authorization", "Bearer "+token)
	deleteRec := httptest.NewRecorder()
	server.router.ServeHTTP(deleteRec, deleteReq)

	if deleteRec.Code != http.StatusNoContent {
		t.Fatalf("expected delete achievement 204, got %d with body %s", deleteRec.Code, deleteRec.Body.String())
	}
}

func loginTestParent(t *testing.T, server *Server) string {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login-parent", bytes.NewBufferString(`{"email":"bunda@example.com","password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	server.router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("login failed with status %d: %s", rec.Code, rec.Body.String())
	}

	var payload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if payload.AccessToken == "" {
		t.Fatalf("expected access token in login response")
	}

	return payload.AccessToken
}
