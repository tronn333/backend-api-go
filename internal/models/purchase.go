package models

import "time"

// PurchaseStatus represents the lifecycle state of a purchase.
type PurchaseStatus string

const (
	// StatusPending marks a purchase that has not yet completed.
	StatusPending PurchaseStatus = "pending"
	// StatusCompleted marks a purchase that completed successfully.
	StatusCompleted PurchaseStatus = "completed"
	// StatusCancelled marks a purchase that was cancelled and refunded.
	StatusCancelled PurchaseStatus = "cancelled"
)

// Purchase represents an order placed by a user for a product.
type Purchase struct {
	ID         int            `json:"id"`
	UserID     int            `json:"user_id"`
	ProductID  int            `json:"product_id"`
	Quantity   int            `json:"quantity"`
	TotalPrice float64        `json:"total_price"`
	Status     PurchaseStatus `json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	// Populated via JOIN
	Product *Product `json:"product,omitempty"`
}

// CreatePurchaseRequest is the request body for creating a purchase.
type CreatePurchaseRequest struct {
	ProductID int `json:"product_id" binding:"required,gt=0"`
	Quantity  int `json:"quantity" binding:"required,gt=0"`
}

// PurchaseHistoryResponse is the paginated response for a user's purchase history.
type PurchaseHistoryResponse struct {
	Purchases []Purchase `json:"purchases"`
	Total     int        `json:"total"`
	Page      int        `json:"page"`
	PageSize  int        `json:"page_size"`
}
