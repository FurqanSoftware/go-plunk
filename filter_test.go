package plunk

import (
	"encoding/json"
	"testing"
)

func TestFilterConditionMarshal(t *testing.T) {
	cond := FilterCondition{
		Logic: LogicAnd,
		Groups: []FilterGroup{
			{Filters: []Filter{
				{Field: "subscribed", Operator: OpEquals, Value: false},
				{Field: "data.score", Operator: OpEquals, Value: 0},
				{Field: "event.purchase", Operator: OpNotTriggered},
			}},
			{Conditions: &FilterCondition{
				Logic: LogicOr,
				Groups: []FilterGroup{
					{Filters: []Filter{{Field: "email.opened", Operator: OpTriggeredWithin, Value: 14, Unit: UnitDays}}},
				},
			}},
		},
	}

	got, err := json.Marshal(cond)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"logic":"AND","groups":[` +
		`{"filters":[` +
		`{"field":"subscribed","operator":"equals","value":false},` +
		`{"field":"data.score","operator":"equals","value":0},` +
		`{"field":"event.purchase","operator":"notTriggered"}]},` +
		`{"filters":[],"conditions":{"logic":"OR","groups":[` +
		`{"filters":[{"field":"email.opened","operator":"triggeredWithin","value":14,"unit":"days"}]}]}}]}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
