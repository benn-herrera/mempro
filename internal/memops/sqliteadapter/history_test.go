package sqliteadapter_test

import (
	"context"
	"encoding/json"
	"testing"

	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter"
)

// A current-state dump is the records as of one commit point: a write
// another connection commits mid-dump shows in none of its records.
func TestDumpRecordsIsOneSnapshot(t *testing.T) {
	ctx := context.Background()
	ops, dir := memopstest.Open(t, backend.SQLite)
	thread := memopstest.SeedThread(t, ops, "prj_1", "excerpt").Spine.ID

	other := sqliteadapter.New(dir, backend.SQLite)
	t.Cleanup(func() {
		if err := other.Close(ctx); err != nil {
			t.Errorf("close second adapter: %v", err)
		}
	})

	fires := map[string]int{}
	err := ops.DumpRecords(ctx, nil, func(rec memops.StoreRecord) error {
		if rec.Kind != memops.StoreRecordThread && rec.Kind != memops.StoreRecordThreadMeta {
			return nil
		}
		var body struct {
			RecallFires int `json:"recall_fires"`
		}
		if err := json.Unmarshal(rec.Record, &body); err != nil {
			t.Fatalf("decode %s record: %v", rec.Kind, err)
		}
		fires[rec.Kind] = body.RecallFires
		if rec.Kind == memops.StoreRecordThread {
			return other.RecordRecallFire(ctx, thread)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("DumpRecords: %v", err)
	}
	got, gotMeta := fires[memops.StoreRecordThread], fires[memops.StoreRecordThreadMeta]
	if got != gotMeta {
		t.Errorf("dump mixes commit points: thread record recall_fires %d, thread-meta record recall_fires %d", got, gotMeta)
	}
}
