package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestTaskProvenanceValidationAndSurfaces(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		db.SkipPGUnavailable(t, err)
	}
	defer m.Close()
	ctx, cancel := context.WithCancel(context.Background())
	s := New(ctx, m, t.TempDir(), t.TempDir(), t.TempDir())
	defer stopTestServer(t, s, cancel)
	token, _ := signJWT(s.jwtKey)
	goal := "Assess http://juice:3000/api/Products and record whether the anonymous route discloses internal data"
	post := func(extra map[string]any) *httptest.ResponseRecorder {
		body, _ := json.Marshal(extra)
		req := httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		return rec
	}
	base := map[string]any{"description": "provenance", "goal": goal}
	if rec := post(base); rec.Code != 400 || !bytes.Contains(rec.Body.Bytes(), []byte("authorisation_basis is required")) {
		t.Fatalf("missing basis: %d %s", rec.Code, rec.Body)
	}
	owner := map[string]any{"description": "provenance", "goal": goal, "authorisation_basis": "owner-request"}
	if rec := post(owner); rec.Code != 400 || !bytes.Contains(rec.Body.Bytes(), []byte("authorisation_note is required")) {
		t.Fatalf("missing note: %d %s", rec.Code, rec.Body)
	}
	owner["authorisation_note"] = "Owner asked for a read-only check"
	owner["created_by"] = "spoofed-caller"
	rec := post(owner)
	if rec.Code != 201 {
		t.Fatalf("valid create: %d %s", rec.Code, rec.Body)
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id, _ := strconv.ParseInt(created.ID, 10, 64)
	t.Cleanup(func() { _ = m.pg.DeleteTask(id) })

	get := func(path string) string {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r := httptest.NewRecorder()
		s.Handler().ServeHTTP(r, req)
		if r.Code != 200 {
			t.Fatalf("%s: %d %s", path, r.Code, r.Body)
		}
		return r.Body.String()
	}
	detail := get("/api/tasks/" + created.ID)
	for _, want := range []string{`"created_by":"api-token"`, `"authorisation_basis":"owner-request"`, "Owner asked"} {
		if !bytes.Contains([]byte(detail), []byte(want)) {
			t.Errorf("detail missing %s: %s", want, detail)
		}
	}
	report := get("/api/report?task=" + created.ID)
	for _, want := range []string{"Created by: api-token", "Authorisation: owner-request", "Owner asked"} {
		if !bytes.Contains([]byte(report), []byte(want)) {
			t.Errorf("report missing %s: %s", want, report)
		}
	}
}
