package service_test

import (
    "testing"
    "github.com/wyw14/cry-144/internal/carriage"
    "github.com/wyw14/cry-144/internal/journal"
    "github.com/wyw14/cry-144/internal/model"
    "github.com/wyw14/cry-144/internal/service"
    "github.com/wyw14/cry-144/internal/track"
)

func TestRecoveryLoadsTrackFencingBeforeCarriage(t *testing.T) {
    store, err := journal.NewStore(t.TempDir()); if err != nil { t.Fatal(err) }
    state := &track.State{}; gate := carriage.NewRecoveryGate(state, carriage.NewController())
    recovery := service.Recovery{Journal: store, Track: state, Carriage: gate}
    if recovery.Restore(model.NewRunID(), 4) { t.Fatal("carriage started without track fencing") }
}
