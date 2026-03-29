package structs

type ReportRequest struct {
	StartDate string `form:"start_date" binding:"required"`
	EndDate   string `form:"end_date" binding:"required"`
}

type SalesReportResponse struct {
	TotalRevenue int64 `json:"total_revenue"`
	TotalOrders  int64 `json:"total_orders"`
}

type OrderReportResponse struct {
	PendingOrders int64 `form:"pending_orders"`
	PaidOrders    int64 `form:"paid_orders"`
}
