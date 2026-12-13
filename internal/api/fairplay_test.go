package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	pb "github.com/openpak/leaderboards/proto/openpak/leaderboards/v1"
)

func TestFairPlayRankVisibility(t *testing.T) {
	e := setup(t)
	r := ref("np", "NPWR04270_00", "points")
	e.submit(t, r, alice, 500)
	e.submit(t, r, bob, 400)
	_, err := e.svc.Store.DB.Exec(e.ctx, `INSERT INTO fairplay_exclusions VALUES ($1,now()+interval '1 hour')`, alice)
	if err != nil {
		t.Fatal(err)
	}
	defer e.svc.Store.DB.Exec(e.ctx, "DELETE FROM fairplay_exclusions")
	rg, err := e.lb.Range(e.ctx, &pb.RangeRequest{Ref: r})
	if err != nil || rg.Total != 1 || len(rg.Entries) != 1 || rg.Entries[0].Rank != 1 || rg.Entries[0].Account != bob {
		t.Fatal(rg, err)
	}
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"Hold":true}`)) }))
	defer remote.Close()
	t.Setenv("FAIRPLAY_URL", remote.URL)
	t.Setenv("FAIRPLAY_INGEST_KEY", "key")
	if result := e.submit(t, r, carol, 900); result.Changed {
		t.Fatal("held score affected board")
	}
	_, err = e.svc.Store.DB.Exec(e.ctx, "UPDATE fairplay_exclusions SET expires=now()")
	if err != nil {
		t.Fatal(err)
	}
	rg, err = e.lb.Range(e.ctx, &pb.RangeRequest{Ref: r})
	if err != nil || rg.Total != 2 || rg.Entries[0].Account != alice {
		t.Fatal(rg, err)
	}
}
