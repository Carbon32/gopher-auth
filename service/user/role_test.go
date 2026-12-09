package user

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"carb-backend/service/auth"
	"carb-backend/service/types"
)

type testAccountStore struct {
	*loginTestUserStore
	actionTokenCalls int
}

func newTestAccountStore() *testAccountStore {
	return &testAccountStore{loginTestUserStore: &loginTestUserStore{}}
}

func (s *testAccountStore) testAccount() *types.User {
	account := TestUserStruct()
	account.Role = types.RoleTest
	return account
}

func (s *testAccountStore) GetUserById(int) (*types.User, error) {
	return s.testAccount(), nil
}

func (s *testAccountStore) GetUserByEmail(string) (*types.User, error) {
	return s.testAccount(), nil
}

func (s *testAccountStore) CreateActionToken(context.Context, int, string, string, string, time.Time) error {
	s.actionTokenCalls++
	return nil
}

func requestAsTestAccount(handler http.HandlerFunc, method, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/", strings.NewReader(body))
	request = request.WithContext(context.WithValue(request.Context(), auth.UserIdKey, 1))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestTestAccountCannotChangeEmailOrPassword(t *testing.T) {
	store := newTestAccountStore()
	handler := NewHandler(store)

	emailResponse := requestAsTestAccount(handler.updateEmail, http.MethodPut,
		`{"email":"new@example.com", "password":"hello_world123"}`)
	if emailResponse.Code != http.StatusForbidden {
		t.Fatalf("email change status = %d, want %d", emailResponse.Code, http.StatusForbidden)
	}

	passwordResponse := requestAsTestAccount(handler.updatePassword, http.MethodPut,
		`{"password":"hello_world123", "new_password":"another_password123"}`)
	if passwordResponse.Code != http.StatusForbidden {
		t.Fatalf("password change status = %d, want %d", passwordResponse.Code, http.StatusForbidden)
	}
}

func TestTestAccountDoesNotReceivePasswordResetToken(t *testing.T) {
	store := newTestAccountStore()
	handler := NewHandler(store)
	request := httptest.NewRequest(http.MethodPost, "/password/forgot", strings.NewReader(`{"email":"carbon@test.com"}`))
	recorder := httptest.NewRecorder()
	handler.forgotPassword(recorder, request)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("forgot-password status = %d, want %d", recorder.Code, http.StatusAccepted)
	}
	if store.actionTokenCalls != 0 {
		t.Fatalf("created %d password-reset tokens for test account, want 0", store.actionTokenCalls)
	}
}
