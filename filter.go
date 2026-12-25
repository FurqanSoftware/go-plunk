package plunk

import "encoding/json"

// Filter logic constants.
const (
	LogicAnd = "AND"
	LogicOr  = "OR"
)

// Filter operator constants.
const (
	OpEquals             = "equals"
	OpNotEquals          = "notEquals"
	OpContains           = "contains"
	OpNotContains        = "notContains"
	OpGreaterThan        = "greaterThan"
	OpLessThan           = "lessThan"
	OpGreaterThanOrEqual = "greaterThanOrEqual"
	OpLessThanOrEqual    = "lessThanOrEqual"
	OpExists             = "exists"
	OpNotExists          = "notExists"
	OpWithin             = "within"
	OpOlderThan          = "olderThan"
	OpTriggered          = "triggered"
	OpTriggeredWithin    = "triggeredWithin"
	OpTriggeredOlderThan = "triggeredOlderThan"
	OpNotTriggered       = "notTriggered"
	OpNotTriggeredWithin = "notTriggeredWithin"
	OpMemberOfSegment    = "memberOfSegment"
	OpNotMemberOfSegment = "notMemberOfSegment"
)

// Filter unit constants.
const (
	UnitDays    = "days"
	UnitHours   = "hours"
	UnitMinutes = "minutes"
)

// FilterCondition is a boolean tree of contact filters. Logic is one of the
// Logic* constants and combines the groups. At least one group is required.
//
// See https://docs.useplunk.com/segment-filters for the supported fields and
// operators.
type FilterCondition struct {
	Logic  string        `json:"logic"`
	Groups []FilterGroup `json:"groups"`
}

// FilterGroup is a group of filters within a [FilterCondition]. A contact must
// match all of Filters, and the nested Conditions if set.
type FilterGroup struct {
	Filters    []Filter         `json:"filters"`
	Conditions *FilterCondition `json:"conditions,omitempty"`
}

// MarshalJSON implements [json.Marshaler]. It encodes nil Filters as an empty
// array, as the field is required by the API.
func (g FilterGroup) MarshalJSON() ([]byte, error) {
	type group FilterGroup
	if g.Filters == nil {
		g.Filters = []Filter{}
	}
	return json.Marshal(group(g))
}

// Filter tests a single field of a contact.
type Filter struct {
	// Field is the field to test, such as "email", "data.plan",
	// "event.purchase", "email.opened" or "segment.<id>".
	Field string `json:"field"`

	// Operator is one of the Op* constants.
	Operator string `json:"operator"`

	// Value is the value to compare with. For operators that take a unit, it is
	// the number of units.
	Value any `json:"value,omitempty"`

	// Unit is one of the Unit* constants. It is required by [OpWithin],
	// [OpOlderThan], [OpTriggeredWithin], [OpTriggeredOlderThan] and
	// [OpNotTriggeredWithin].
	Unit string `json:"unit,omitempty"`
}
