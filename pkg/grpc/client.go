package grpc

import (
	"context"
	"errors"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/ecommerce/be-api-gin/internal/config"
	"github.com/ecommerce/be-api-gin/internal/models"
)

// Common errors
var (
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrInternal     = errors.New("internal error")
)

// Clients holds all gRPC client connections
type Clients struct {
	userConn      *grpc.ClientConn
	listingConn   *grpc.ClientConn
	inventoryConn *grpc.ClientConn
	config        *config.Config
}

// NewClients creates and initializes all gRPC client connections
// Connections are established asynchronously and will automatically retry if services are unavailable
func NewClients(cfg *config.Config) (*Clients, error) {
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		// Removed WithBlock() to allow async connection establishment and automatic retries
	}

	// Connect to User Service (non-blocking)
	userConn, err := grpc.Dial(cfg.UserServiceAddr, opts...)
	if err != nil {
		return nil, err
	}

	// Connect to Listing Service (non-blocking)
	listingConn, err := grpc.Dial(cfg.ListingServiceAddr, opts...)
	if err != nil {
		userConn.Close()
		return nil, err
	}

	// Connect to Inventory Service (non-blocking)
	inventoryConn, err := grpc.Dial(cfg.InventoryServiceAddr, opts...)
	if err != nil {
		userConn.Close()
		listingConn.Close()
		return nil, err
	}

	log.Printf("gRPC clients initialized for: user=%s, listing=%s, inventory=%s",
		cfg.UserServiceAddr, cfg.ListingServiceAddr, cfg.InventoryServiceAddr)

	return &Clients{
		userConn:      userConn,
		listingConn:   listingConn,
		inventoryConn: inventoryConn,
		config:        cfg,
	}, nil
}

// Close closes all gRPC connections
func (c *Clients) Close() {
	if c.userConn != nil {
		c.userConn.Close()
	}
	if c.listingConn != nil {
		c.listingConn.Close()
	}
	if c.inventoryConn != nil {
		c.inventoryConn.Close()
	}
}

// HealthCheck checks the health of all connected services
// A connection is considered healthy if it's in READY or IDLE state
// IDLE means the connection hasn't been used yet but can establish connection when needed
func (c *Clients) HealthCheck(ctx context.Context) map[string]bool {
	isHealthy := func(conn *grpc.ClientConn) bool {
		if conn == nil {
			return false
		}
		state := conn.GetState().String()
		// READY: Connection is established and ready
		// IDLE: Connection hasn't been used yet but will connect when needed
		return state == "READY" || state == "IDLE"
	}

	return map[string]bool{
		"user-service":      isHealthy(c.userConn),
		"listing-service":   isHealthy(c.listingConn),
		"inventory-service": isHealthy(c.inventoryConn),
	}
}

// handleGRPCError converts gRPC errors to application errors
func handleGRPCError(err error) error {
	if err == nil {
		return nil
	}

	st, ok := status.FromError(err)
	if !ok {
		return err
	}

	switch st.Code() {
	case codes.NotFound:
		return ErrNotFound
	case codes.PermissionDenied, codes.Unauthenticated:
		return ErrUnauthorized
	default:
		return ErrInternal
	}
}

// --- Listing Service Methods ---
// V2 BREAKING CHANGES: All product responses now use new structured types

// ListProducts fetches products from the listing service
// V2 BREAKING: Returns Product with PriceInfo instead of float64 price
func (c *Clients) ListProducts(ctx context.Context, page, limit int, category, search string) ([]*models.Product, int64, error) {
	// TODO: Implement actual gRPC call when proto files are available
	// V2: Return mock data with new structured types
	products := []*models.Product{
		{
			ID:          "prod-001",
			Name:        "Sample Product",
			Description: "A sample product for testing",
			Price: models.PriceInfo{
				Amount:       2999, // V2 BREAKING: cents instead of dollars
				Currency:     "USD",
				DisplayValue: "$29.99",
			},
			Category: "electronics",
			Images: []models.ImageInfo{
				{URL: "https://example.com/img1.jpg", IsPrimary: true},
			},
			VendorID:    "vendor-001", // V2 BREAKING: was seller_id
			IsAvailable: true,         // V2 BREAKING: was inStock
			SKU:         "SKU-001",
		},
	}
	return products, 1, nil
}

// GetProduct fetches a single product from the listing service
// V2 BREAKING: Returns Product with PriceInfo instead of float64 price
func (c *Clients) GetProduct(ctx context.Context, id string) (*models.Product, error) {
	// TODO: Implement actual gRPC call
	if id == "not-found" {
		return nil, ErrNotFound
	}
	return &models.Product{
		ID:          id,
		Name:        "Sample Product",
		Description: "A sample product for testing",
		Price: models.PriceInfo{
			Amount:       2999, // V2 BREAKING: cents instead of dollars
			Currency:     "USD",
			DisplayValue: "$29.99",
		},
		Category: "electronics",
		Images: []models.ImageInfo{
			{URL: "https://example.com/img1.jpg", IsPrimary: true},
		},
		VendorID:    "vendor-001", // V2 BREAKING: was seller_id
		IsAvailable: true,         // V2 BREAKING: was inStock
		SKU:         "SKU-001",
	}, nil
}

// CreateProduct creates a new product via the listing service
// V2 BREAKING: Returns Product with new field names and types
func (c *Clients) CreateProduct(ctx context.Context, req *models.CreateProductRequest, userID string) (*models.Product, error) {
	// TODO: Implement actual gRPC call
	// V2: Convert request price to PriceInfo
	images := make([]models.ImageInfo, len(req.Images))
	for i, url := range req.Images {
		images[i] = models.ImageInfo{URL: url, IsPrimary: i == 0}
	}

	return &models.Product{
		ID:          "prod-new",
		Name:        req.Name,
		Description: req.Description,
		Price: models.PriceInfo{
			Amount:       int64(req.Price * 100), // Convert to cents
			Currency:     "USD",
			DisplayValue: "$" + string(rune(int(req.Price))),
		},
		Category:    req.Category,
		Images:      images,
		VendorID:    userID, // V2 BREAKING: was SellerID
		IsAvailable: true,   // V2 BREAKING: was Available
		SKU:         "SKU-NEW",
	}, nil
}

// UpdateProduct updates an existing product
// V2 BREAKING: Returns Product with new field names
func (c *Clients) UpdateProduct(ctx context.Context, id string, req *models.UpdateProductRequest, userID string) (*models.Product, error) {
	// TODO: Implement actual gRPC call
	return &models.Product{
		ID:       id,
		VendorID: userID, // V2 BREAKING: was SellerID
	}, nil
}

// DeleteProduct deletes a product
func (c *Clients) DeleteProduct(ctx context.Context, id, userID string) error {
	// TODO: Implement actual gRPC call
	return nil
}

// --- Inventory Service Methods ---
// Note: Inventory type kept for internal compatibility
// External API should migrate to StockLevel

// GetInventory gets inventory for a product
func (c *Clients) GetInventory(ctx context.Context, productID string) (*models.Inventory, error) {
	// TODO: Implement actual gRPC call
	return &models.Inventory{
		ProductID: productID,
		Quantity:  100,
		Reserved:  5,
		Available: true,
	}, nil
}

// InitializeInventory sets up initial inventory for a new product
func (c *Clients) InitializeInventory(ctx context.Context, productID string, quantity int32) error {
	// TODO: Implement actual gRPC call
	return nil
}

// UpdateInventory updates inventory quantity
func (c *Clients) UpdateInventory(ctx context.Context, productID string, quantity int32, operation string) (*models.Inventory, error) {
	// TODO: Implement actual gRPC call
	return &models.Inventory{
		ProductID: productID,
		Quantity:  quantity,
		Available: quantity > 0,
	}, nil
}

// CheckInventory checks if requested quantity is available
func (c *Clients) CheckInventory(ctx context.Context, productID string, quantity int32) (bool, error) {
	// TODO: Implement actual gRPC call
	return true, nil
}

// ReserveInventory reserves inventory for an order
func (c *Clients) ReserveInventory(ctx context.Context, productID string, quantity int32) (string, error) {
	// TODO: Implement actual gRPC call
	return "reservation-" + productID, nil
}

// CancelReservation cancels an inventory reservation
func (c *Clients) CancelReservation(ctx context.Context, reservationID string) error {
	// TODO: Implement actual gRPC call
	return nil
}

// --- User/Order Service Methods ---
// V2 BREAKING CHANGES: All order responses now use new structured types

// ListOrders fetches orders for a user
// V2 BREAKING: Returns Order with CustomerID instead of UserID, LineItems instead of Items
func (c *Clients) ListOrders(ctx context.Context, userID string, page, limit int, statusFilter string) ([]*models.Order, int64, error) {
	// TODO: Implement actual gRPC call
	return []*models.Order{}, 0, nil
}

// GetOrder fetches a single order
// V2 BREAKING: Returns Order with new field structure
func (c *Clients) GetOrder(ctx context.Context, orderID, userID string) (*models.Order, error) {
	// TODO: Implement actual gRPC call
	if orderID == "not-found" {
		return nil, ErrNotFound
	}
	return &models.Order{
		ID:         orderID,
		CustomerID: userID, // V2 BREAKING: was UserID
		OrderStatus: models.OrderStatus{ // V2 BREAKING: was Status string
			Code:        "pending",
			DisplayName: "Pending",
			UpdatedAt:   time.Now(),
		},
		Totals: models.OrderTotals{
			GrandTotal: models.MoneyAmount{
				Amount:       0,
				Currency:     "USD",
				DisplayValue: "$0.00",
			},
		},
		ShippingAddr: models.AddressV2{
			Line1:       "",
			City:        "",
			State:       "",
			PostalCode:  "",
			CountryCode: "US",
		},
	}, nil
}

// CreateOrder creates a new order
// V2 BREAKING: Returns Order with new field structure
func (c *Clients) CreateOrder(ctx context.Context, userID string, req *models.CreateOrderRequest, reservationIDs []string) (*models.Order, error) {
	// TODO: Implement actual gRPC call
	var lineItems []models.LineItem
	var totalCents int64
	for _, item := range req.Items {
		unitPriceCents := int64(2999) // Would come from product lookup
		lineTotalCents := int64(item.Quantity) * unitPriceCents

		lineItem := models.LineItem{
			ListingID: item.ProductID, // V2 BREAKING: was ProductID
			SKU:       "SKU-" + item.ProductID,
			Title:     "Product " + item.ProductID, // V2 BREAKING: was ProductName
			Quantity:  item.Quantity,
			UnitPrice: models.MoneyAmount{ // V2 BREAKING: was float64
				Amount:       unitPriceCents,
				Currency:     "USD",
				DisplayValue: "$29.99",
			},
			LineTotal: models.MoneyAmount{ // V2 BREAKING: was TotalPrice float64
				Amount:       lineTotalCents,
				Currency:     "USD",
				DisplayValue: "$" + string(rune(lineTotalCents/100)),
			},
		}
		lineItems = append(lineItems, lineItem)
		totalCents += lineTotalCents
	}

	return &models.Order{
		ID:         "order-new",
		CustomerID: userID, // V2 BREAKING: was UserID
		LineItems:  lineItems, // V2 BREAKING: was Items
		OrderStatus: models.OrderStatus{ // V2 BREAKING: was Status string
			Code:        "pending",
			DisplayName: "Pending",
			UpdatedAt:   time.Now(),
		},
		Totals: models.OrderTotals{ // V2 BREAKING: was TotalAmount float64
			Subtotal: models.MoneyAmount{
				Amount:       totalCents,
				Currency:     "USD",
				DisplayValue: "$" + string(rune(totalCents/100)),
			},
			Tax: models.MoneyAmount{
				Amount:       0,
				Currency:     "USD",
				DisplayValue: "$0.00",
			},
			Shipping: models.MoneyAmount{
				Amount:       0,
				Currency:     "USD",
				DisplayValue: "$0.00",
			},
			GrandTotal: models.MoneyAmount{
				Amount:       totalCents,
				Currency:     "USD",
				DisplayValue: "$" + string(rune(totalCents/100)),
			},
		},
		ShippingAddr: models.AddressV2{ // V2 BREAKING: was Address
			Line1:       req.ShippingAddr.Street, // V2 BREAKING: street split to line1/line2
			City:        req.ShippingAddr.City,
			State:       req.ShippingAddr.State,
			PostalCode:  req.ShippingAddr.PostalCode,
			CountryCode: req.ShippingAddr.Country, // V2 BREAKING: was Country
		},
		ReservationIDs: reservationIDs,
	}, nil
}

// UpdateOrderStatus updates the status of an order
// V2 BREAKING: Returns Order with OrderStatus struct instead of Status string
func (c *Clients) UpdateOrderStatus(ctx context.Context, orderID, userID, statusCode string) (*models.Order, error) {
	// TODO: Implement actual gRPC call
	return &models.Order{
		ID:         orderID,
		CustomerID: userID, // V2 BREAKING: was UserID
		OrderStatus: models.OrderStatus{ // V2 BREAKING: was Status string
			Code:        statusCode,
			DisplayName: statusCode, // Would be properly formatted
			UpdatedAt:   time.Now(),
		},
	}, nil
}

// CancelOrder cancels an order
func (c *Clients) CancelOrder(ctx context.Context, orderID, userID string) error {
	// TODO: Implement actual gRPC call
	return nil
}
