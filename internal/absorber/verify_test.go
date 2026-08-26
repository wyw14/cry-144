package absorber_test

import (
    "testing"
    "github.com/wyw14/cry-144/internal/absorber"
    "github.com/wyw14/cry-144/internal/model"
    "github.com/wyw14/cry-144/internal/tank"
)

func TestDepthRevisionInvalidatesPriorReflectionWindow(t *testing.T) {
    controller := absorber.NewController(tank.NewBoundary()); run := model.NewRunID(); oldRevision := model.NewRevisionID(); newRevision := model.NewRevisionID()
    if !controller.AddReflection(run, oldRevision, 3).Valid(oldRevision) { t.Fatal("initial reflection was not ready") }
    controller.AddReflection(run, newRevision, 1)
    if controller.ReflectionReady(run, newRevision) { t.Fatal("old depth evidence remained calibrated") }
}
