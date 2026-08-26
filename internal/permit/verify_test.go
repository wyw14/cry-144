package permit_test

import (
    "testing"
    "time"
    "github.com/wyw14/cry-144/internal/model"
    "github.com/wyw14/cry-144/internal/permit"
    "github.com/wyw14/cry-144/internal/probe"
)

func TestWavePermitRequiresIndependentProbeSources(t *testing.T) {
    run := model.NewRunID(); revision := model.NewRevisionID(); collection := probe.NewCollection()
    collection.Add(model.NewEvidence(run, revision, "probe-a", model.EvidenceWaveTime, 0.1, time.Unix(1700000000, 0)))
    evaluator := permit.NewEvaluator(); result := permit.SyncWaveSources(evaluator, run, collection.IndependentSources(run), true)
    if result.Allowed { t.Fatal("derived values from one probe counted as independent") }
}
