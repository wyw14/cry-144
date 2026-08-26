package track_test

import (
    "testing"
    "github.com/wyw14/cry-144/internal/carriage"
    "github.com/wyw14/cry-144/internal/model"
)

func TestCoordinateRevisionInvalidatesPositionWindow(t *testing.T) {
    oldRevision := model.NewRevisionID(); state := carriage.NewPositionState(oldRevision)
    state.SetWindow(10, 20); state.Observe(15)
    newRevision := model.NewRevisionID(); state.UpdateRevision(newRevision); state.Observe(15)
    if state.Snapshot().Entered { t.Fatal("old coordinate window remained valid") }
}
