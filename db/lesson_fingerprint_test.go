package db

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func lessonTask(t *testing.T, d *DB, tag string) *Task {
	t.Helper()
	tk, err := d.CreateTask("lesson "+tag, "goal", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.DeleteTask(tk.ID) })
	return tk
}

func lessonFinding(t *testing.T, d *DB, taskID int64, vulnclass, summary, evidence, status, verification string, poe int) int64 {
	t.Helper()
	var id int64
	if err := d.QueryRow(`
		INSERT INTO findings(task_id,vulnclass,name,summary,severity,status,verification_status,poe_level,evidence)
		VALUES ($1,$2,'probe',$3,'high',$4,$5,$6,$7) RETURNING id`,
		taskID, vulnclass, summary, status, verification, poe, evidence).Scan(&id); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM findings WHERE id=$1`, id) })
	return id
}

func cleanupLessons(t *testing.T, d *DB, cuePrefix string) {
	t.Helper()
	del := func() { _, _ = d.Exec(`DELETE FROM rsi_lessons WHERE cue LIKE $1`, cuePrefix+"%") }
	del()
	t.Cleanup(del)
}

func lessonCount(t *testing.T, d *DB, taskID int64) []Lesson {
	t.Helper()
	ls, err := d.TaskLessons(t.Context(), taskID, 50)
	if err != nil {
		t.Fatal(err)
	}
	return ls
}

func TestExtractLessonsIgnoresUnverifiedFinding(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	tk := lessonTask(t, d, fmt.Sprintf("unverified-%d", time.Now().UnixNano()))
	lessonFinding(t, d, tk.ID, "cue-unverified", "https://app.example.com/a?x=1", "GET https://app.example.com/a?x=1", "confirmed", "unverified", 0)
	if n, err := d.ExtractLessonsForTask(t.Context(), tk.ID); err != nil || n != 0 {
		t.Fatalf("extracted=%d err=%v, want 0 (unverified)", n, err)
	}
}

func TestExtractLessonsVerifiedFindingBecomesLesson(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	cue := fmt.Sprintf("cue-verified-%d", time.Now().UnixNano())
	cleanupLessons(t, d, cue)
	tk := lessonTask(t, d, cue)
	lessonFinding(t, d, tk.ID, cue, "https://app.example.com/a?x=1", "GET https://app.example.com/a?x=1", "confirmed", "verified", 3)
	if n, err := d.ExtractLessonsForTask(t.Context(), tk.ID); err != nil || n != 1 {
		t.Fatalf("extracted=%d err=%v, want 1", n, err)
	}
	var verified bool
	var fp string
	if err := d.QueryRow(`SELECT source_verified, fingerprint FROM rsi_lessons WHERE cue=$1`, cue).Scan(&verified, &fp); err != nil {
		t.Fatal(err)
	}
	if !verified || fp == "" {
		t.Fatalf("verified=%v fingerprint=%q, want true and non-empty", verified, fp)
	}
}

func TestLessonFingerprintStableAcrossQueryOrder(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	cue := fmt.Sprintf("cue-order-%d", time.Now().UnixNano())
	cleanupLessons(t, d, cue)
	tk := lessonTask(t, d, cue)
	lessonFinding(t, d, tk.ID, cue, "first", "GET https://app.example.com/a?x=1&y=2", "confirmed", "verified", 3)
	lessonFinding(t, d, tk.ID, cue, "second", "GET https://app.example.com/a?y=2&x=1", "confirmed", "verified", 3)
	if n, err := d.ExtractLessonsForTask(t.Context(), tk.ID); err != nil || n != 1 {
		t.Fatalf("extracted=%d err=%v, want 1 lesson across query order", n, err)
	}
	var support int
	if err := d.QueryRow(`SELECT COUNT(*) FROM rsi_lesson_evidence e JOIN rsi_lessons l ON l.id=e.lesson_id WHERE l.cue=$1 AND e.withdrawn_at IS NULL`, cue).Scan(&support); err != nil {
		t.Fatal(err)
	}
	if support != 2 {
		t.Fatalf("evidence=%d, want 2", support)
	}
}

func TestLessonFingerprintSeparatesParameter(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	cue := fmt.Sprintf("cue-param-%d", time.Now().UnixNano())
	cleanupLessons(t, d, cue)
	tk := lessonTask(t, d, cue)
	lessonFinding(t, d, tk.ID, cue, "same", "GET https://app.example.com/a?x=1", "confirmed", "verified", 3)
	lessonFinding(t, d, tk.ID, cue, "same", "GET https://app.example.com/a?y=1", "confirmed", "verified", 3)
	if n, err := d.ExtractLessonsForTask(t.Context(), tk.ID); err != nil || n != 2 {
		t.Fatalf("extracted=%d err=%v, want 2 lessons for different parameters", n, err)
	}
}

func TestLessonFingerprintFallsBackWhenEmpty(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	cue := fmt.Sprintf("cue-empty-%d", time.Now().UnixNano())
	cleanupLessons(t, d, cue)
	tk := lessonTask(t, d, cue)
	// No URL/path/asset: the fingerprint is empty and the cue|action key decides.
	lessonFinding(t, d, tk.ID, cue, "same label", "seen", "confirmed", "verified", 3)
	lessonFinding(t, d, tk.ID, cue, "same label", "seen", "confirmed", "verified", 3)
	if n, err := d.ExtractLessonsForTask(t.Context(), tk.ID); err != nil || n != 1 {
		t.Fatalf("extracted=%d err=%v, want 1 fallback lesson", n, err)
	}
	var fp string
	if err := d.QueryRow(`SELECT fingerprint FROM rsi_lessons WHERE cue=$1`, cue).Scan(&fp); err != nil {
		t.Fatal(err)
	}
	if fp != "" {
		t.Fatalf("fingerprint=%q, want empty", fp)
	}
}

func TestLessonEvidenceCapHoldsAtEight(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	cue := fmt.Sprintf("cue-cap-%d", time.Now().UnixNano())
	cleanupLessons(t, d, cue)
	tk := lessonTask(t, d, cue)
	for range 9 {
		lessonFinding(t, d, tk.ID, cue, "label", "GET https://app.example.com/a?x=1", "confirmed", "verified", 3)
	}
	if _, err := d.ExtractLessonsForTask(t.Context(), tk.ID); err != nil {
		t.Fatal(err)
	}
	var evidence int
	if err := d.QueryRow(`SELECT COUNT(*) FROM rsi_lesson_evidence e JOIN rsi_lessons l ON l.id=e.lesson_id WHERE l.cue=$1`, cue).Scan(&evidence); err != nil {
		t.Fatal(err)
	}
	if evidence > 8 {
		t.Fatalf("evidence=%d, want at most 8", evidence)
	}
}

func TestLessonFingerprintCarriesIntoEvidenceDetail(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	cue := fmt.Sprintf("cue-detail-%d", time.Now().UnixNano())
	cleanupLessons(t, d, cue)
	tk := lessonTask(t, d, cue)
	lessonFinding(t, d, tk.ID, cue, "label", "GET https://app.example.com/a?x=1", "confirmed", "verified", 3)
	if _, err := d.ExtractLessonsForTask(t.Context(), tk.ID); err != nil {
		t.Fatal(err)
	}
	var detail string
	if err := d.QueryRow(`SELECT e.detail FROM rsi_lesson_evidence e JOIN rsi_lessons l ON l.id=e.lesson_id WHERE l.cue=$1`, cue).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail, "fp=fp:") {
		t.Fatalf("evidence detail %q missing fingerprint", detail)
	}
}
