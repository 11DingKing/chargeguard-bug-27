package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTaskBehavior(t *testing.T) {
	rr := httptest.NewRecorder()
	TaskHTTPHandler(rr, httptest.NewRequest("GET", "/task?tenant=runan&kind=extinguisher_expired&status=open", nil))
	body := rr.Body.String()
	if !strings.Contains(body, "\"total\":1") || strings.Contains(body, "barrier_missing") {
		t.Fatalf("body=%s", body)
	}
}
