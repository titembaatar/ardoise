package models

import "time"

type PeriodStats struct {
	From           time.Time
	To             time.Time
	TotalRevenue   int
	CashRevenue    int
	CardRevenue    int
	UnknownRevenue int
	TabCount       int
	ItemsSold      int
	TopByQty       []ItemStat
	TopByRevenue   []ItemStat
	ByCategory     []CategoryStat
	AllItems       []ItemStat
}

type Waiter struct {
	Id            int
	Name          string
	IsAdmin       bool
	SortAlpha     bool
	MustChangePin bool
	Theme         string
	Accent        string
	LightMode     bool
}

type Tab struct {
	Id            int    // internal autoincrement
	DisplayId     string // e.g. "251028-003", generated on creation
	Name          string // set by waiter, default to DisplayId
	WaiterId      int
	Status        string    // "active" | "paid"
	OpenedAt      time.Time // use for sorting
	ClosedAt      *time.Time
	Rounds        []Round
	Total         int    // cents, sum of Round.SubTotal
	PaymentMethod string // "cash" | "card" | ""
}

type Round struct {
	Id            int
	TabId         int
	RoundNum      int // 1-based, incremental per tab
	WaiterId      int
	Status        string // "active" | "paid"
	CreatedAt     time.Time
	ClosedAt      *time.Time
	Items         []RoundItem
	SubTotal      int    // cents
	PaymentMethod string // "cash" | "card" | ""
}

type Category struct {
	Id   int
	Name string
}

type CategoryStat struct {
	Name     string
	Revenue  int
	Quantity int
}

type SubCategory struct {
	Id         int
	CategoryId int
	Name       string
}

type Item struct {
	Id            int
	Name          string
	CategoryId    int
	CategoryName  string
	SubCatId      *int
	SubCatName    string
	Price         int  // cents
	Available     bool // soft delete / out of stock toggle
	Variants      []ItemVariant
	VariantGroups []VariantGroup
	Addons        []ItemAddon
	AddonGroups   []AddonGroup
}

type ItemStat struct {
	Name     string
	Quantity int
	Revenue  int
}

type ItemVariant struct {
	Id        int
	ItemId    int
	Name      string
	Price     *int // nil = inherit item price
	PriceMod  *string
	IsDefault bool
	GroupName string
}

type RoundItem struct {
	Id          int
	RoundId     int
	ItemId      int
	ItemName    string // denormalized snapshot, for history accuracy
	VariantId   *int
	VariantName string
	Price       int // cents, snapshot at order time
	Quantity    int
	LineTotal   int // Price * Quantity
	Note        string
	Addons      []RoundItemAddon
}

type RoundItemAddon struct {
	Id          int
	RoundItemId int
	AddonName   string
	Quantity    int
}

type VariantGroupItem struct {
	Id        int
	GroupId   int
	Name      string
	Price     *int
	PriceMod  *string
	IsDefault bool
}

type VariantGroup struct {
	Id    int
	Name  string
	Items []VariantGroupItem
}

type AddonGroup struct {
	Id    int
	Name  string
	Items []AddonGroupItem
}

type AddonGroupItem struct {
	Id      int
	GroupId int
	Name    string
}

type ItemAddon struct {
	Id        int
	ItemId    int
	Name      string
	GroupName string
}
