package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
)

// A confirmed item recorded through the finding path must render a non-empty
// Findings section at /api/report. Regression for the pass that wrote every
// adjudication as a fact and left "Confirmed findings: 0".
func TestReportRendersRecordedFinding(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		db.SkipPGUnavailable(t, err)
	}
	defer m.Close()
	task, err := m.CreateTask("findings report", "confirm an item", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	taskID, _ := strconv.ParseInt(task.ID, 10, 64)
	defer func() { _ = m.pg.DeleteTask(taskID) }()

	if _, err := task.Store.RecordFinding(context.Background(), db.RecordFindingInput{
		TaskID:    taskID,
		VulnClass: "cwe-287",
		Name:      "saml-federation-session",
		Severity:  "critical",
		Summary:   "federated login lands an authenticated session",
		Evidence:  "GET /My_Grade_Report -> 200 with .ASPXAUTH set",
		Worker:    "worker",
	}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	s := New(ctx, m, t.TempDir(), t.TempDir(), t.TempDir())
	defer stopTestServer(t, s, cancel)
	token, err := signJWT(s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/report?task="+task.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("report status=%d body=%s", rec.Code, rec.Body.String())
	}
	md := rec.Body.String()
	if !strings.Contains(md, "- Confirmed findings: **1**") {
		t.Fatalf("summary did not count the finding:\n%s", md)
	}
	if !strings.Contains(md, "## Findings") || !strings.Contains(md, "saml-federation-session") {
		t.Fatalf("findings section missing the finding:\n%s", md)
	}
}
