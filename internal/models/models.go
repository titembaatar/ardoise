package models

import "time"

type Waiter struct {
    Id   int
    Name string
}

type Tab struct {
    Id        int        // internal autoincrement
    DisplayId string     // e.g. "251028-003", generated on creation
    Name      string     // set by waiter, default to DisplayId
    WaiterId  int
    Status    string     // "active" | "paid"
    OpenedAt  time.Time  // use for sorting
    ClosedAt  *time.Time
    Rounds    []Round
    Total     int        // cents, sum of Round.SubTotal
}

type Round struct {
    Id        int
    TabId     int
    RoundNum  int         // 1-based, incremental per tab
    WaiterId  int
    CreatedAt time.Time
    Items     []RoundItem
    SubTotal  int         // cents
}

type RoundItem struct {
    Id        int
    RoundId   int
    ItemId    int
    ItemName  string // denormalized snapshot, for history accuracy
    Price     int    // cents, snapshot at order time
    Quantity  int
    LineTotal int    // Price * Quantity
}

type Item struct {
    Id         int
    Name       string
    CategoryId int
    SubCatId   *int
    Price      int    // cents
    Available  bool   // soft delete / out of stock toggle
}

type Category struct {
    Id   int
    Name string
}

type SubCategory struct {
    Id         int
    CategoryId int
    Name       string
}
