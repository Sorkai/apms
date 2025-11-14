package repository

import "time"

// Organization represents the organizations table.
type Organization struct {
	OrgID       string
	Name        string
	Type        string
	ParentOrgID *string
	CreatedAt   time.Time
}

type User struct {
	UserID       string
	OrgID        string
	Username     string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
}

type Project struct {
	ProjectID   string
	ClientOrgID string
	Name        string
	Status      string
	CreatedAt   time.Time
}

type Order struct {
	OrderID       string
	ProjectID     string
	SupplierOrgID string
	CreatedBy     *string
	Status        string
	CreatedAt     time.Time
}

type OrderItem struct {
	OrderItemID string
	OrderID     string
	PanelTypeID string
	Quantity    int
}

type Shipment struct {
	ShipmentID   string
	OrderID      string
	TargetTeamID string
	Status       string
	ShippedAt    *time.Time
	CreatedAt    time.Time
}

type Panel struct {
	PanelID     string
	ShipmentID  string
	PanelTypeID string
	Status      string
	ReceivedAt  *time.Time
	ReceivedBy  *string
	InstalledAt *time.Time
	InstalledBy *string
}
