package spy

import "testing"

func TestKindIsCostlyForTheCensusAndPageForTheRest(t *testing.T) {
	for path, want := range map[string]string{
		"sysManagers/engineManager/hogs": KindCostly, "SYSMANAGERS/enginemanager/HOGS": KindCostly,
		"platform diagnostics/flash disk free": KindCostly, "localHistory/Trend": KindCostly, "console/console.txt": KindCostly,
		"niagaraNetwork/stations/S/pointsClient": KindCostly, "niagaraNetwork/stations/S/pointsServer": KindCostly,
		"": KindPage, "metrics": KindPage, "localHistory": KindPage, "console": KindPage, "platform diagnostics": KindPage,
		"sysManagers/engineManager/asyncQueue": KindPage, "sysManagers/engineManager": KindPage,
		"localHistory/a/b": KindPage, "niagaraNetwork/stations/S": KindPage, "niagaraNetwork/stations/S/client": KindPage,
		"nav/localhost/station/localHistory/x": KindPage,
	} {
		if got := Kind(path); got != want {
			t.Errorf("Kind(%q) = %s, want %s", path, got, want)
		}
	}
}

func TestEveryCostlyRowStatesItsReasonAndSource(t *testing.T) {
	for _, c := range CostlyPages {
		if c.Pattern == "" || c.Why == "" || c.Source == "" {
			t.Errorf("incomplete row: %+v", c)
		}
	}
}
