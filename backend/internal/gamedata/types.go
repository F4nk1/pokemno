package gamedata

type BaseStats struct {
	HP    int `json:"hp"`
	Atk   int `json:"atk"`
	Def   int `json:"def"`
	SpAtk int `json:"spAtk"`
	SpDef int `json:"spDef"`
	Spd   int `json:"spd"`
}

type MegaForm struct {
	FormConst string    `json:"formConst"`
	Name      string    `json:"name"`
	StoneItem string    `json:"stoneItem"`
	Types     []string  `json:"types"`
	BaseStats BaseStats `json:"baseStats"`
	BST       int       `json:"bst"`
	Abilities []string  `json:"abilities"`
}

type LevelUpMove struct {
	Level int    `json:"level"`
	Move  string `json:"move"`
}

type EvolutionRule struct {
	Method        string `json:"method"`
	TargetConst   string `json:"targetConst"`
	TargetID      int    `json:"targetId"`
	Level         int    `json:"level,omitempty"`
	Item          string `json:"item,omitempty"`
	Move          string `json:"move,omitempty"`
	Gender        string `json:"gender,omitempty"`
	MinFriendship int    `json:"minFriendship,omitempty"`
	TimeOfDay     string `json:"timeOfDay,omitempty"`
	HeldItem      string `json:"heldItem,omitempty"`
}

type Species struct {
	ConstName            string          `json:"constName"`
	SpeciesID            int             `json:"speciesId"`
	Generation           int             `json:"generation"`
	Name                 string          `json:"name"`
	Types                []string        `json:"types"`
	BaseStats            BaseStats       `json:"baseStats"`
	BST                  int             `json:"bst"`
	CatchRate            int             `json:"catchRate"`
	ExpYield             int             `json:"expYield"`
	GrowthRate           string          `json:"growthRate"`
	GenderRatio          int             `json:"genderRatio"`
	EVYield              BaseStats       `json:"evYield"`
	Abilities            []string        `json:"abilities"`
	IsLegendaryOrSpecial bool            `json:"isLegendaryOrSpecial"`
	Stage                int             `json:"stage"`
	FamilyRootID         int             `json:"familyRootId"`
	EvolvesTo            []string        `json:"evolvesTo"`
	Evolutions           []EvolutionRule `json:"evolutions"`
	MegaEvolutions       []MegaForm      `json:"megaEvolutions"`
	LevelUpMoves         []LevelUpMove   `json:"levelUpMoves"`
}

type Move struct {
	MoveID           string `json:"-"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	Type             string `json:"type"`
	Category         string `json:"category"` // physical | special | status
	Effect           string `json:"effect"`
	Power            int    `json:"power"`
	Accuracy         int    `json:"accuracy"`
	PP               int    `json:"pp"`
	Priority         int    `json:"priority"`
	CritStage        int    `json:"critStage"`
	AbsorbPct        int    `json:"absorbPct"`
	RecoilPct        int    `json:"recoilPct"`
	StrikeCount      int    `json:"strikeCount"`
	MultiHit         bool   `json:"multiHit"`
	FixedDamage      int    `json:"fixedDamage"`
	MakesContact     bool   `json:"makesContact"`
	IsPowder         bool   `json:"isPowder"`
	SelfDestruct     bool   `json:"selfDestruct"`
	Target           string `json:"target"`
	StatusEffect     string `json:"statusEffect"`
	AdditionalEffect string `json:"additionalEffect"`
	AdditionalChance int    `json:"additionalChance"`
	AdditionalSelf   bool   `json:"additionalSelf"`
}

type Item struct {
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Price           int      `json:"price"`
	Pocket          string   `json:"pocket"`
	Category        string   `json:"category"`
	IsBall          bool     `json:"isBall"`
	BallID          string   `json:"ballId"`
	BallMult        float64  `json:"ballMult"`
	IsMegaStone     bool     `json:"isMegaStone"`
	IsEvoStone      bool     `json:"isEvoStone"`
	HealHP          int      `json:"healHp"`
	HealFull        bool     `json:"healFull"`
	HealHalf        bool     `json:"healHalf"`
	Revive          bool     `json:"revive"`
	CureStatus       []string `json:"cureStatus"`
	PPRestore        int      `json:"ppRestore"`
	PPAll            bool     `json:"ppAll"`
	BattleStatBoost  string   `json:"battleStatBoost"`
	BattleStatStages int      `json:"battleStatStages"`
	HoldEffect       string   `json:"holdEffect"`
	HoldEffectParam  int      `json:"holdEffectParam"`
	HoldType         string   `json:"holdType"`
	UsableInBattle   bool     `json:"usableInBattle"`
	UsableOverworld bool     `json:"usableOverworld"`
	Equippable      bool     `json:"equippable"`
}

type Ability struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Nature struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	StatUp   string `json:"statUp"`
	StatDown string `json:"statDown"`
}

type WildSlot struct {
	SpeciesID int `json:"speciesId"`
	MinLevel  int `json:"minLevel"`
	MaxLevel  int `json:"maxLevel"`
	Weight    int `json:"weight"`
}

type MapWildEncounters struct {
	EncounterRate int        `json:"encounterRate"`
	MinLevel      int        `json:"minLevel"`
	MaxLevel      int        `json:"maxLevel"`
	LandMons      []WildSlot `json:"landMons"`
	WaterMons     []WildSlot `json:"waterMons"`
	FishingMons   []WildSlot `json:"fishingMons"`
	RockSmashMons []WildSlot `json:"rockSmashMons"`
}

type TypeTable struct {
	Names map[string]string             `json:"names"`
	Chart map[string]map[string]float64 `json:"chart"`
}

type MapConnection struct {
	Map       string `json:"map"`
	Offset    int    `json:"offset"`
	Direction string `json:"direction"`
}

type WorldMap struct {
	MapID         string          `json:"mapId"`
	Name          string          `json:"name"`
	Music         string          `json:"music"`
	Width         int             `json:"width"`
	Height        int             `json:"height"`
	Tier          int             `json:"tier"`
	HasWild       bool            `json:"hasWild"`
	EncounterRate int             `json:"encounterRate"`
	MinLevel      int             `json:"minLevel"`
	MaxLevel      int             `json:"maxLevel"`
	Connections   []MapConnection `json:"connections"`
}

type WorldData struct {
	Spawn struct {
		MapID  string `json:"mapId"`
		X      int    `json:"x"`
		Y      int    `json:"y"`
		Facing string `json:"facing"`
	} `json:"spawn"`
	Maps map[string]WorldMap `json:"maps"`
}

type MapWarp struct {
	X             int             `json:"x"`
	Y             int             `json:"y"`
	Behavior      int             `json:"behavior"`
	DestMap       string          `json:"destMap"`
	DestX         int             `json:"destX"`
	DestY         int             `json:"destY"`
	Gate          *StoryCondition `json:"gate,omitempty"`
	LockedMessage string          `json:"lockedMessage,omitempty"`
}

type MapSign struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Text string `json:"text"`
}

type MapHiddenItem struct {
	X       int    `json:"x"`
	Y       int    `json:"y"`
	ItemID  string `json:"itemId"`
	FlagKey string `json:"flagKey"`
}

type MapFlySpot struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type MapNPC struct {
	ID             string   `json:"id"`
	Sprite         string   `json:"sprite"`
	Name           string   `json:"name"`
	X              int      `json:"x"`
	Y              int      `json:"y"`
	Facing         string   `json:"facing"`
	MovementType   string   `json:"movementType,omitempty"`
	MovementRangeX int      `json:"movementRangeX,omitempty"`
	MovementRangeY int      `json:"movementRangeY,omitempty"`
	PatrolPath     [][2]int `json:"patrolPath,omitempty"`
	PatrolStepMs   int      `json:"patrolStepMs,omitempty"`
	PatrolPauseMs  int      `json:"patrolPauseMs,omitempty"`
	PatrolPhaseMs  int      `json:"patrolPhaseMs,omitempty"`
	Action          string               `json:"action"` // "dialog" | "starter" | "heal" | "shop" | "trainer" | "ferry" | "item_ball" | "obstacle" | "static_encounter" | "story_event"
	Dialog          string               `json:"dialog"`
	TrainerID       string               `json:"trainerId,omitempty"`
	SightRange      int                  `json:"sightRange,omitempty"`
	ShopItems       []string             `json:"shopItems,omitempty"`
	ItemID          string               `json:"itemId,omitempty"`
	Quantity        int                  `json:"quantity,omitempty"`
	HMRequired      string               `json:"hmRequired,omitempty"`
	FlagKey         string               `json:"flagKey,omitempty"`
	ShowIf          *StoryCondition      `json:"showIf,omitempty"`
	StaticEncounter *StaticEncounterSpec `json:"staticEncounter,omitempty"`
	StoryEventID    string               `json:"storyEventId,omitempty"`
}

type TrainerMember struct {
	SpeciesID  int        `json:"speciesId"`
	Level      int        `json:"level"`
	HeldItemID string     `json:"heldItemId,omitempty"`
	AbilityID  string     `json:"abilityId,omitempty"`
	Nature     string     `json:"nature,omitempty"`
	IsShiny    bool       `json:"isShiny,omitempty"`
	IVs        *BaseStats `json:"ivs,omitempty"`
	EVs        *BaseStats `json:"evs,omitempty"`
	Moves      []string   `json:"moves,omitempty"`
}

type TrainerDef struct {
	TrainerID   string          `json:"trainerId"`
	Name        string          `json:"name"`
	ClassName   string          `json:"className"`
	IsGymLeader bool            `json:"isGymLeader"`
	BadgeID     string          `json:"badgeId"`
	BadgeName   string          `json:"badgeName"`
	BadgeOrder  int             `json:"badgeOrder"`
	RewardMoney int             `json:"rewardMoney"`
	Items       []string        `json:"items,omitempty"`
	Party       []TrainerMember `json:"party"`
}

type MapCollisionData struct {
	MapID          string          `json:"mapId"`
	Name           string          `json:"name"`
	Music          string          `json:"music"`
	MapType        string          `json:"mapType"`
	Width          int             `json:"width"`
	Height         int             `json:"height"`
	Tier           int             `json:"tier"`
	HasWild        bool            `json:"hasWild"`
	HasWater       bool            `json:"hasWater"`
	IsInterior     bool            `json:"isInterior"`
	BattleEnv      string          `json:"battleEnv"`
	EncounterRate  int             `json:"encounterRate"`
	MinLevel       int             `json:"minLevel"`
	MaxLevel       int             `json:"maxLevel"`
	RequiredBadges int             `json:"requiredBadges"`
	Walkable       []int           `json:"walkable"`
	TallGrass      []int           `json:"tallGrass"`
	Behaviors      []int           `json:"behaviors"`
	Elevations     []int           `json:"elevations"`
	Connections    []MapConnection `json:"connections"`
	Warps          []MapWarp       `json:"warps"`
	NPCs           []MapNPC        `json:"npcs"`
	Signs          []MapSign       `json:"signs"`
	HiddenItems    []MapHiddenItem `json:"hiddenItems"`
	Triggers       []MapTrigger    `json:"triggers,omitempty"`
	FlySpot        *MapFlySpot     `json:"flySpot,omitempty"`
	DiveMap        string          `json:"diveMap,omitempty"`
	DiveSpot       *MapFlySpot     `json:"diveSpot,omitempty"`
	EmergeMap      string          `json:"emergeMap,omitempty"`
	EmergeSpot     *MapFlySpot     `json:"emergeSpot,omitempty"`
}
