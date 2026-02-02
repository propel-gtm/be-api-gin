package models

import "time"

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string `json:"message"`
}

// PaginatedResponse represents a paginated response
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int64       `json:"total"`
	TotalPages int64       `json:"total_pages"`
}

// ProductsResponse represents a paginated products response
type ProductsResponse struct {
	Products []*Product `json:"products"`
	Page     int        `json:"page"`
	Limit    int        `json:"limit"`
	Total    int64      `json:"total"`
}

// =============================================================================
// V2 BREAKING CHANGES - Product Domain
// These changes break compatibility with svc-listing-spring
// =============================================================================

// PriceInfo represents structured pricing information (V2 BREAKING CHANGE)
// Previously: price was a simple float64
// Now: price is a nested object with currency support
type PriceInfo struct {
	Amount       int64  `json:"amount"`        // Price in smallest currency unit (cents)
	Currency     string `json:"currency"`      // ISO 4217 currency code
	DisplayValue string `json:"display_value"` // Formatted price string
}

// ImageInfo represents structured image information (V2 NEW)
type ImageInfo struct {
	URL       string `json:"url"`
	Alt       string `json:"alt,omitempty"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	IsPrimary bool   `json:"is_primary,omitempty"`
}

// Product represents a product (V2 BREAKING CHANGES)
// - price: Changed from float64 to PriceInfo object (breaks svc-listing-spring)
// - seller_id: Renamed to vendor_id (breaks svc-listing-spring)
// - stock: Removed, use inventory endpoint instead (breaks svc-inventory-rails)
// - inStock: Renamed to is_available (breaks frontend and svc-listing-spring)
// - images: Changed to structured ImageInfo array (breaks svc-listing-spring)
// - createdAt/updatedAt: Changed from camelCase to snake_case
type Product struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Price       PriceInfo   `json:"price"`                // BREAKING: was float64
	Category    string      `json:"category,omitempty"`
	ImageUrl    string      `json:"image_url,omitempty"`  // BREAKING: was imageUrl (camelCase)
	Images      []ImageInfo `json:"images,omitempty"`     // BREAKING: was []string
	VendorID    string      `json:"vendor_id,omitempty"`  // BREAKING: was seller_id
	IsAvailable bool        `json:"is_available"`         // BREAKING: was inStock
	Condition   string      `json:"condition,omitempty"`  // NEW: product condition
	SKU         string      `json:"sku,omitempty"`        // NEW: stock keeping unit
	CreatedAt   time.Time   `json:"created_at,omitempty"` // BREAKING: was createdAt (camelCase)
	UpdatedAt   time.Time   `json:"updated_at,omitempty"` // BREAKING: was updatedAt (camelCase)
}

// CreateProductRequest represents a request to create a product
type CreateProductRequest struct {
	Name         string   `json:"name" binding:"required,min=1,max=200"`
	Description  string   `json:"description" binding:"max=5000"`
	Price        float64  `json:"price" binding:"required,gt=0"`
	Category     string   `json:"category" binding:"required"`
	Images       []string `json:"images"`
	InitialStock int32    `json:"initial_stock" binding:"gte=0"`
}

// UpdateProductRequest represents a request to update a product
type UpdateProductRequest struct {
	Name        *string   `json:"name,omitempty" binding:"omitempty,min=1,max=200"`
	Description *string   `json:"description,omitempty" binding:"omitempty,max=5000"`
	Price       *float64  `json:"price,omitempty" binding:"omitempty,gt=0"`
	Category    *string   `json:"category,omitempty"`
	Images      *[]string `json:"images,omitempty"`
}

// =============================================================================
// V2 BREAKING CHANGES - Inventory Domain
// These changes break compatibility with svc-inventory-rails
// =============================================================================

// StockLevel represents detailed stock information (V2 BREAKING CHANGE)
// Previously: Inventory with simple quantity
// Now: StockLevel with warehouse-aware inventory (breaks svc-inventory-rails)
type StockLevel struct {
	ListingID      string `json:"listing_id"`           // BREAKING: was product_id
	VariantID      string `json:"variant_id,omitempty"` // NEW: variant support
	SKU            string `json:"sku"`                  // NEW: SKU identifier
	WarehouseID    string `json:"warehouse_id"`         // NEW: multi-warehouse support
	TotalQuantity  int32  `json:"total_quantity"`       // BREAKING: was quantity
	ReservedCount  int32  `json:"reserved_count"`       // BREAKING: was reserved
	AvailableCount int32  `json:"available_count"`      // NEW: computed available
	OnOrderCount   int32  `json:"on_order_count"`       // NEW: incoming stock
	StockStatus    string `json:"stock_status"`         // BREAKING: was bool available, now enum
	LowStockAlert  bool   `json:"low_stock_alert"`      // NEW: alert flag
	LastCountedAt  string `json:"last_counted_at"`      // NEW: audit timestamp
}

// Inventory is deprecated, use StockLevel instead
// Kept for backwards compatibility in internal code only
type Inventory struct {
	ProductID string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
	Reserved  int32  `json:"reserved"`
	Available bool   `json:"available"`
}

// UpdateInventoryRequest represents a request to update inventory
type UpdateInventoryRequest struct {
	Quantity  int32  `json:"quantity" binding:"required"`
	Operation string `json:"operation" binding:"required,oneof=set add subtract"`
}

// =============================================================================
// V2 BREAKING CHANGES - Order Domain
// These changes break compatibility with svc-user-django
// =============================================================================

// AddressV2 represents a shipping or billing address (V2 BREAKING CHANGE)
// - street: Split into line1/line2 (breaks svc-user-django)
// - country: Renamed to country_code (breaks svc-user-django)
type AddressV2 struct {
	Line1       string `json:"line1"`               // BREAKING: was street
	Line2       string `json:"line2,omitempty"`     // NEW: additional line
	City        string `json:"city"`
	State       string `json:"state"`
	PostalCode  string `json:"postal_code"`
	CountryCode string `json:"country_code"`        // BREAKING: was country
	Phone       string `json:"phone,omitempty"`     // NEW: contact phone
	FullName    string `json:"full_name,omitempty"` // NEW: recipient name
}

// MoneyAmount represents a monetary value (V2 NEW)
type MoneyAmount struct {
	Amount       int64  `json:"amount"`        // Amount in smallest currency unit
	Currency     string `json:"currency"`      // ISO 4217 currency code
	DisplayValue string `json:"display_value"` // Formatted string
}

// OrderStatus represents structured order status (V2 NEW)
type OrderStatus struct {
	Code        string    `json:"code"`         // pending, confirmed, processing, shipped, delivered, cancelled
	DisplayName string    `json:"display_name"` // Human-readable status
	UpdatedAt   time.Time `json:"updated_at"`
	UpdatedBy   string    `json:"updated_by,omitempty"`
}

// OrderTotals represents structured order totals (V2 NEW)
type OrderTotals struct {
	Subtotal   MoneyAmount `json:"subtotal"`
	Tax        MoneyAmount `json:"tax"`
	Shipping   MoneyAmount `json:"shipping"`
	Discount   MoneyAmount `json:"discount,omitempty"`
	GrandTotal MoneyAmount `json:"grand_total"`
}

// LineItem represents an item in an order (V2 BREAKING CHANGE)
// Previously: OrderItem with simple fields
type LineItem struct {
	ListingID string      `json:"listing_id"`           // BREAKING: was product_id
	VariantID string      `json:"variant_id,omitempty"` // NEW: variant support
	SKU       string      `json:"sku"`                  // NEW: SKU
	Title     string      `json:"title"`                // BREAKING: was product_name
	Quantity  int32       `json:"quantity"`
	UnitPrice MoneyAmount `json:"unit_price"`          // BREAKING: was float64
	LineTotal MoneyAmount `json:"line_total"`          // BREAKING: was total_price (float64)
	ImageURL  string      `json:"image_url,omitempty"` // NEW: product image
}

// Order represents an order (V2 BREAKING CHANGES)
// - user_id: Renamed to customer_id (breaks svc-user-django)
// - total_amount: Changed to structured OrderTotals (breaks svc-user-django)
// - items: Changed to line_items with LineItem type (breaks svc-user-django)
// - status: Changed to structured OrderStatus (breaks svc-user-django)
type Order struct {
	ID             string       `json:"id"`
	CustomerID     string       `json:"customer_id"`               // BREAKING: was user_id
	LineItems      []LineItem   `json:"line_items"`                // BREAKING: was items
	OrderStatus    OrderStatus  `json:"order_status"`              // BREAKING: was status (string)
	Totals         OrderTotals  `json:"totals"`                    // BREAKING: was total_amount (float64)
	ShippingAddr   AddressV2    `json:"shipping_address"`          // BREAKING: changed to AddressV2
	BillingAddr    *AddressV2   `json:"billing_address,omitempty"` // NEW: separate billing
	ReservationIDs []string     `json:"reservation_ids,omitempty"`
	PaymentMethod  string       `json:"payment_method,omitempty"` // NEW: payment info
	Notes          string       `json:"notes,omitempty"`          // NEW: order notes
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

// =============================================================================
// Deprecated Types - Kept for internal backwards compatibility only
// DO NOT use these in new code
// =============================================================================

// OrderItem is deprecated, use LineItem instead
type OrderItem struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int32   `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	TotalPrice  float64 `json:"total_price"`
}

// Address is deprecated, use AddressV2 instead
type Address struct {
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

// =============================================================================
// Request Types
// =============================================================================

// CreateOrderRequest represents a request to create an order
type CreateOrderRequest struct {
	Items        []CreateOrderItem `json:"items" binding:"required,min=1,dive"`
	ShippingAddr Address           `json:"shipping_address" binding:"required"`
}

// CreateOrderItem represents an item in a create order request
type CreateOrderItem struct {
	ProductID string `json:"product_id" binding:"required"`
	Quantity  int32  `json:"quantity" binding:"required,gt=0"`
}

// UpdateOrderStatusRequest represents a request to update order status
type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending confirmed processing shipped delivered cancelled"`
}

// =============================================================================
// User Domain
// =============================================================================

// User represents a user
type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}
