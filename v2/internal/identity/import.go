package identity

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
)

// ImportSignature binds one provider snapshot to its destination service, owner and issue time.
func ImportSignature(secret, clientID, subject, timestamp string, rawBody []byte) []byte {
	bodyDigest := sha256.Sum256(rawBody)
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "ad-astra-import-v1\n%s\n%s\n%s\n%x", clientID, subject, timestamp, bodyDigest)
	return mac.Sum(nil)
}

// Snapshot retains upstream payloads for provenance, alongside the fields the
// game can materialize. Bungie IDs remain strings throughout.
type Snapshot struct {
	Complete       json.RawMessage  `json:"complete,omitempty"`
	MembershipType int              `json:"membershipType"`
	MembershipID   string           `json:"membershipId"`
	Character      Character        `json:"character"`
	Inventory      Inventory        `json:"inventory"`
	Progression    json.RawMessage  `json:"progression"`
	Account        *AccountSnapshot `json:"account,omitempty"`
	Activities     json.RawMessage  `json:"activities,omitempty"`
	Advisors       json.RawMessage  `json:"advisors,omitempty"`
	Warnings       []string         `json:"warnings,omitempty"`
}
type Character struct {
	Base  CharacterBase   `json:"characterBase"`
	Level int             `json:"characterLevel"`
	Raw   json.RawMessage `json:"source,omitempty"`
}
type CharacterBase struct {
	PeerView struct {
		Equipment []struct {
			Hash uint32 `json:"itemHash"`
			Dyes []Dye  `json:"dyes"`
		} `json:"equipment"`
	} `json:"peerView"`
	RaceHash      uint32          `json:"raceHash"`
	MembershipID  string          `json:"membershipId"`
	CharacterID   string          `json:"characterId"`
	ClassType     int             `json:"classType"`
	RaceType      int             `json:"raceType"`
	GenderType    int             `json:"genderType"`
	PowerLevel    int             `json:"powerLevel"`
	Customization json.RawMessage `json:"customization"`
}
type Inventory struct {
	Buckets    map[string][]Bucket `json:"buckets"`
	Currencies []Currency          `json:"currencies,omitempty"`
}
type Bucket struct {
	Hash  uint32 `json:"bucketHash"`
	Items []Item `json:"items"`
}
type Dye struct {
	ChannelHash uint32 `json:"channelHash"`
	DyeHash     uint32 `json:"dyeHash"`
}
type Item struct {
	Dyes               []Dye           `json:"dyes,omitempty"`
	Nodes              []TalentNode    `json:"nodes,omitempty"`
	Objectives         []ItemObjective `json:"objectives,omitempty"`
	TalentGridHash     uint32          `json:"talentGridHash,omitempty"`
	Progression        *Progression    `json:"progression,omitempty"`
	ItemLevel          int             `json:"itemLevel"`
	QualityLevel       int             `json:"qualityLevel"`
	EquipRequiredLevel int             `json:"equipRequiredLevel"`
	Hash               uint32          `json:"itemHash"`
	ID                 string          `json:"itemInstanceId"`
	Equipped           bool            `json:"isEquipped"`
	Stack              int             `json:"stackSize"`
	Locked             bool            `json:"locked"`
	State              int             `json:"state"`
	PrimaryStat        *struct {
		Value int `json:"value"`
	} `json:"primaryStat"`
	Raw json.RawMessage `json:"source,omitempty"`
}

type TalentNode struct {
	Hash      uint32 `json:"nodeHash"`
	Step      int    `json:"stepIndex"`
	Activated bool   `json:"isActivated"`
	State     int    `json:"state"`
	Hidden    bool   `json:"hidden"`
}

type ItemObjective struct {
	Hash     uint32 `json:"objectiveHash"`
	Progress *int32 `json:"progress"`
	Complete bool   `json:"isComplete"`
}

type Progression struct {
	Hash    uint32 `json:"progressionHash"`
	Current int32  `json:"currentProgress"`
	Daily   int32  `json:"dailyProgress"`
	Weekly  int32  `json:"weeklyProgress"`
}

func (i *Item) UnmarshalJSON(b []byte) error {
	type plain Item
	var p plain
	if e := json.Unmarshal(b, &p); e != nil {
		return e
	}
	*i = Item(p)
	if len(i.Raw) == 0 {
		i.Raw = append([]byte(nil), b...)
	}
	return nil
}
func (c *Character) UnmarshalJSON(b []byte) error {
	type plain Character
	var p plain
	if e := json.Unmarshal(b, &p); e != nil {
		return e
	}
	*c = Character(p)
	if len(c.Raw) == 0 {
		c.Raw = append([]byte(nil), b...)
	}
	return nil
}

// AccountSnapshot is fetched with the linked owner's OAuth token. A pointer in
// Snapshot distinguishes an older character-only snapshot from an empty vault.
type AccountSnapshot struct {
	Inventory Inventory       `json:"inventory"`
	Vault     []Bucket        `json:"vault"`
	Raw       json.RawMessage `json:"source,omitempty"`
	Advisors  json.RawMessage `json:"advisors,omitempty"`
	Triumphs  json.RawMessage `json:"triumphs,omitempty"`
}
