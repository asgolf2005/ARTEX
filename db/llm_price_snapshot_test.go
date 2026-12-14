package db

import (
	"fmt"
	"math"
	"testing"
	"time"
)

func newPricedProfile(t *testing.T, d *DB, name string, in, out float64) int64 {
	t.Helper()
	id, err := d.SaveProfile(&LLMProfile{Name: name, Format: "openai", Model: "m", PriceInputPerM: in, PriceOutputPerM: out})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func cleanupPriced(t *testing.T, d *DB, taskID string, profileID int64) {
	t.Helper()
	_, _ = d.Exec(`DELETE FROM llm_usage WHERE task_id=$1`, taskID)
	_, _ = d.Exec(`DELETE FROM llm_profiles WHERE id=$1`, profileID)
}

// Editing a profile price must not move the cost of rows already written.
func TestLLMUsagePriceSnapshotImmutable(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	name := fmt.Sprintf("snap-%d", time.Now().UnixNano())
	taskID := name + "-task"
	id := newPricedProfile(t, d, name, 2, 4)
	defer cleanupPriced(t, d, taskID, id)

	if err := d.InsertLLMUsage(&LLMUsage{TaskID: taskID, Worker: "worker", ProfileName: name, InputTokens: 1_000_000, OutputTokens: 1_000_000}); err != nil {
		t.Fatal(err)
	}
	got, err := d.TaskSpendUSD(taskID)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-6) > 1e-9 {
		t.Fatalf("spend = %v, want 6", got)
	}
	// Retroactive price edit: the historical row keeps its snapshot.
	p, err := d.ProfileByID(id)
	if err != nil {
		t.Fatal(err)
	}
	p.PriceInputPerM, p.PriceOutputPerM = 100, 200
	if _, err := d.SaveProfile(p); err != nil {
		t.Fatal(err)
	}
	got, err = d.TaskSpendUSD(taskID)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-6) > 1e-9 {
		t.Fatalf("spend after price edit = %v, want 6 (snapshot must win)", got)
	}
}

// A duplicate profile name would make the by-name roll-up pick an arbitrary row.
func TestLLMProfileNameUnique(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	name := fmt.Sprintf("dup-%d", time.Now().UnixNano())
	id := newPricedProfile(t, d, name, 1, 1)
	defer cleanupPriced(t, d, "none", id)
	if _, err := d.SaveProfile(&LLMProfile{Name: name, Format: "openai", Model: "m"}); err == nil {
		t.Fatal("second profile with the same name was accepted, want unique violation")
	}
}

// Pre-migration rows carry a NULL snapshot; they must still price via the live join.
func TestLLMUsageNullSnapshotFallsBack(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	name := fmt.Sprintf("null-%d", time.Now().UnixNano())
	taskID := name + "-task"
	id := newPricedProfile(t, d, name, 2, 4)
	defer cleanupPriced(t, d, taskID, id)

	if _, err := d.Exec(`INSERT INTO llm_usage(task_id, worker, profile_name, input_tokens, output_tokens)
VALUES($1,'worker',$2,1000000,1000000)`, taskID, name); err != nil {
		t.Fatal(err)
	}
	got, err := d.TaskSpendUSD(taskID)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-6) > 1e-9 {
		t.Fatalf("fallback spend = %v, want 6", got)
	}
}

// No rows, and only unpriced rows, must return 0 rather than NULL/NaN.
func TestTaskSpendUSDUnpricedIsZero(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	if got, err := d.TaskSpendUSD("no-such-task"); err != nil || got != 0 {
		t.Fatalf("no rows: got %v, %v; want 0, nil", got, err)
	}
	name := fmt.Sprintf("free-%d", time.Now().UnixNano())
	taskID := name + "-task"
	id := newPricedProfile(t, d, name, 0, 0)
	defer cleanupPriced(t, d, taskID, id)
	if err := d.InsertLLMUsage(&LLMUsage{TaskID: taskID, Worker: "worker", ProfileName: name, InputTokens: 1000, OutputTokens: 1000}); err != nil {
		t.Fatal(err)
	}
	if got, err := d.TaskSpendUSD(taskID); err != nil || got != 0 {
		t.Fatalf("unpriced: got %v, %v; want 0, nil", got, err)
	}
}

// The list/detail metric must carry the same USD figure beside the token counts.
func TestTaskListMetricsSpendUSD(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	name := fmt.Sprintf("metric-%d", time.Now().UnixNano())
	id := newPricedProfile(t, d, name, 2, 4)
	tk, err := d.CreateTask("spend metric", "goal", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	taskID := fmt.Sprintf("%d", tk.ID)
	defer cleanupPriced(t, d, taskID, id)
	defer d.DeleteTask(tk.ID)

	if err := d.InsertLLMUsage(&LLMUsage{TaskID: taskID, Worker: "worker", ProfileName: name, InputTokens: 1_000_000, OutputTokens: 1_000_000}); err != nil {
		t.Fatal(err)
	}
	m, err := d.TaskListMetrics(tk.ExplorationID)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(m.SpendUSD-6) > 1e-9 {
		t.Fatalf("metric spend = %v, want 6", m.SpendUSD)
	}
}
