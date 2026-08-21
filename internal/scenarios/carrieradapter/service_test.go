package carrieradapter_test

import (
	"reflect"
	"testing"
	"transitmesh/internal/scenarios/carrieradapter"
)

func TestCarrierAdapterStartupPublicBehavior(t *testing.T) {
	defer func() {
		if v := recover(); v != nil {
			t.Fatalf("empty provider loader panicked: %v", v)
		}
	}()
	c := carrieradapter.NewCoordinator()
	if got := c.FirstFunding("carrier-new", "capacity-1"); !reflect.DeepEqual(got, []string{"capacity-1"}) {
		t.Fatalf("unexpected funding bucket %v", got)
	}
}
