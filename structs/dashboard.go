package structs

type DashboardResponse struct {
	TotalRevenue  float64 `json:"total_revenue"`
	TotalOrders   int64   `json:"total_orders"`
	TotalProduct  int64   `json:"total_product"`
	TotalCustomer int64   `json:"total_customer"`
	PendingOrders int64   `json:"pending_orders"`
	PaidOrders    int64   `json:"paid_orders"`
}

type OrderResponse struct {
	Id        int64   `json:"id"`
	Customer  string  `json:"customer"`
	Total     float64 `json:"total"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}
