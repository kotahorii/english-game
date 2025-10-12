package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kotahorii/english-game/backend/internal/app/service"
)

func TestCreateWord_Unauthorized(t *testing.T) {
	handler, err := NewAPIHandler(fakeServices{})
	if err != nil {
		t.Fatalf("failed to build handler: %v", err)
	}
	server, err := NewServer(handler, SecurityHandlerImpl{})
	if err != nil {
		t.Fatalf("failed to create server: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/words", strings.NewReader(`{"lemma":"test"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	server.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.Code)
	}
}

type fakeServices struct{}

func (fakeServices) Word() *service.WordService         { return &service.WordService{} }
func (fakeServices) Review() *service.ReviewService     { return &service.ReviewService{} }
func (fakeServices) Social() *service.SocialService     { return &service.SocialService{} }
func (fakeServices) Quota() *service.QuotaService       { return &service.QuotaService{} }
func (fakeServices) Progress() *service.ProgressService { return &service.ProgressService{} }
