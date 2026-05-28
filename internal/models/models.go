package ardoise

type Table struct {
	TableId    int
	TableName  string
	WaiterName string
	Date       string
	Order      []Round
}

type Round struct {
	Date   string
	Drinks []OrderItem
	Food   []OrderItem
}

type OrderItem struct {
	Name        string
	Price       float64
	Category    string
	SubCategory string
}

