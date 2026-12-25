package plunk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"
)

func TestCreateSegment(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/segments" {
			t.Errorf("path = %s, want /segments", r.URL.Path)
		}

		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		json.Unmarshal(body, &req)
		if req["name"] != "Premium Users" {
			t.Errorf("name = %v, want Premium Users", req["name"])
		}
		if req["type"] != "DYNAMIC" {
			t.Errorf("type = %v, want DYNAMIC", req["type"])
		}
		if req["description"] != "On the premium plan" {
			t.Errorf("description = %v, want On the premium plan", req["description"])
		}
		cond, _ := req["condition"].(map[string]any)
		if cond["logic"] != "AND" {
			t.Errorf("condition = %v, want the condition", req["condition"])
		}
		if req["trackMembership"] != true {
			t.Errorf("trackMembership = %v, want true", req["trackMembership"])
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"id":              "seg1",
			"name":            "Premium Users",
			"description":     "On the premium plan",
			"type":            "DYNAMIC",
			"condition":       cond,
			"trackMembership": true,
			"memberCount":     42,
		})
	})

	condition := &FilterCondition{
		Logic: LogicAnd,
		Groups: []FilterGroup{
			{Filters: []Filter{{Field: "data.plan", Operator: OpEquals, Value: "premium"}}},
		},
	}
	resp, err := c.CreateSegment(context.Background(), &CreateSegmentRequest{
		Name:            "Premium Users",
		Description:     "On the premium plan",
		Type:            SegmentDynamic,
		Condition:       condition,
		TrackMembership: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != "seg1" {
		t.Errorf("id = %s, want seg1", resp.ID)
	}
	if resp.MemberCount != 42 {
		t.Errorf("memberCount = %d, want 42", resp.MemberCount)
	}
	if !reflect.DeepEqual(resp.Condition, condition) {
		t.Errorf("condition = %+v, want %+v", resp.Condition, condition)
	}
}

func TestListSegments(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/segments" {
			t.Errorf("path = %s, want /segments", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]map[string]any{
			{
				"id":              "seg1",
				"name":            "Premium Users",
				"description":     nil,
				"type":            "DYNAMIC",
				"condition":       map[string]any{"logic": "OR", "groups": []any{}},
				"trackMembership": true,
				"memberCount":     42,
			},
			{
				"id":              "seg2",
				"name":            "Free Users",
				"description":     nil,
				"type":            "STATIC",
				"condition":       nil,
				"trackMembership": false,
				"memberCount":     100,
			},
		})
	})

	segments, err := c.ListSegments(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(segments) != 2 {
		t.Fatalf("len(segments) = %d, want 2", len(segments))
	}
	if segments[0].ID != "seg1" {
		t.Errorf("segments[0].id = %s, want seg1", segments[0].ID)
	}
	if segments[0].Condition == nil || segments[0].Condition.Logic != LogicOr {
		t.Errorf("segments[0].condition = %+v, want logic OR", segments[0].Condition)
	}
	if segments[1].Type != SegmentStatic {
		t.Errorf("segments[1].type = %s, want STATIC", segments[1].Type)
	}
	if segments[1].Condition != nil {
		t.Errorf("segments[1].condition = %+v, want nil", segments[1].Condition)
	}
	if segments[1].MemberCount != 100 {
		t.Errorf("segments[1].memberCount = %d, want 100", segments[1].MemberCount)
	}
}
