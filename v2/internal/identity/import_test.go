package identity

import (
	"encoding/json"
	"testing"
)

func TestSnapshotAndItemUnmarshalJSON(t *testing.T) {
	t.Run("captures raw json when source omitted", func(t *testing.T) {
		raw := `{
			"membershipType": 2,
			"membershipId": "4611686018428388122",
			"character": {
				"characterLevel": 40,
				"characterBase": {
					"membershipId": "4611686018428388122",
					"characterId": "2305843009213693952",
					"classType": 0,
					"powerLevel": 320
				}
			},
			"inventory": {
				"buckets": {
					"Equippable": [{
						"bucketHash": 1498876634,
						"items": [{
							"itemHash": 3688594190,
							"itemInstanceId": "6917529027641081856",
							"isEquipped": true,
							"stackSize": 1,
							"primaryStat": {"value": 335},
							"objectives": [{"objectiveHash": 1001, "progress": 5, "isComplete": false}],
							"nodes": [{"nodeHash": 2002, "stepIndex": 1, "isActivated": true}]
						}]
					}]
				}
			}
		}`

		var snap Snapshot
		if err := json.Unmarshal([]byte(raw), &snap); err != nil {
			t.Fatalf("unmarshal snapshot: %v", err)
		}
		if snap.MembershipID != "4611686018428388122" || snap.Character.Level != 40 {
			t.Fatalf("unexpected snapshot header: %+v", snap)
		}
		if len(snap.Character.Raw) == 0 {
			t.Fatal("expected Character.Raw to be populated from JSON")
		}
		if snap.Account != nil {
			t.Fatalf("expected nil Account snapshot when omitted, got %+v", snap.Account)
		}

		items := snap.Inventory.Buckets["Equippable"][0].Items
		if len(items) != 1 {
			t.Fatalf("expected 1 item, got %d", len(items))
		}
		item := items[0]
		if item.Hash != 3688594190 || item.ID != "6917529027641081856" || !item.Equipped {
			t.Fatalf("unexpected item: %+v", item)
		}
		if item.PrimaryStat == nil || item.PrimaryStat.Value != 335 {
			t.Fatalf("unexpected primary stat: %+v", item.PrimaryStat)
		}
		if len(item.Objectives) != 1 || item.Objectives[0].Progress == nil || *item.Objectives[0].Progress != 5 {
			t.Fatalf("unexpected objectives: %+v", item.Objectives)
		}
		if len(item.Nodes) != 1 || !item.Nodes[0].Activated {
			t.Fatalf("unexpected nodes: %+v", item.Nodes)
		}
		if len(item.Raw) == 0 {
			t.Fatal("expected Item.Raw to be populated from JSON")
		}
	})

	t.Run("preserves explicit source field", func(t *testing.T) {
		var item Item
		if err := json.Unmarshal([]byte(`{"itemHash":123,"source":{"upstream":true}}`), &item); err != nil {
			t.Fatalf("unmarshal item: %v", err)
		}
		if string(item.Raw) != `{"upstream":true}` {
			t.Fatalf("Item.Raw = %s, want explicit source", item.Raw)
		}

		var ch Character
		if err := json.Unmarshal([]byte(`{"characterLevel":20,"source":{"orig":1}}`), &ch); err != nil {
			t.Fatalf("unmarshal character: %v", err)
		}
		if string(ch.Raw) != `{"orig":1}` {
			t.Fatalf("Character.Raw = %s, want explicit source", ch.Raw)
		}
	})
}
