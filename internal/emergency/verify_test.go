package emergency_test

import (
    "errors"
    "testing"
    "time"
    "github.com/wyw14/cry-144/internal/carriage"
    "github.com/wyw14/cry-144/internal/emergency"
    "github.com/wyw14/cry-144/internal/wave"
    "github.com/wyw14/cry-144/internal/model"
)

func TestEmergencyResultPreservesCarriageBrakeFailure(t *testing.T) {
    brake := emergency.NewBrake(carriage.NewController(), wave.NewController())
    result := brake.Execute(model.NewRunID(), "missing", 3, errors.New("pressure low"), time.Unix(1700000000, 0))
    if result.Secured { t.Fatal("brake failure was hidden by wave stop") }
    if result.Error() == nil { t.Fatal("emergency failure was lost") }
}
