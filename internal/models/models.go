package models

import "time"

type OrganizationType string

const (
	OrgTypeClient   OrganizationType = "Client"
	OrgTypeSupplier OrganizationType = "Supplier"
	OrgTypeTeam     OrganizationType = "Team"
)

type UserRole string

const (
	UserRoleAdmin   UserRole = "Admin"
	UserRoleManager UserRole = "Manager"
	UserRoleWorker  UserRole = "Worker"
)

// Status constants
const (
	OrderStatusPending    = "Pending"
	OrderStatusProcessing = "Processing"
	OrderStatusShipped    = "Shipped"
	OrderStatusCompleted  = "Completed"
)

const (
	ShipmentStatusPreparing = "Preparing"
	ShipmentStatusInTransit = "In-Transit"
	ShipmentStatusDelivered = "Delivered"
)

const (
	PanelStatusProduced  = "Produced"
	PanelStatusShipped   = "Shipped"
	PanelStatusReceived  = "Received"
	PanelStatusInstalled = "Installed"
)

// Auth
type AuthLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthLoginResponse struct {
	Token    string           `json:"token"`
	UserID   string           `json:"user_id"`
	OrgID    string           `json:"org_id"`
	Role     OrganizationType `json:"role"`
	UserRole UserRole         `json:"user_role"`
}

// Projects
type ProjectCreateRequest struct {
	Name        string `json:"name" binding:"required"`
	ClientOrgID string `json:"client_org_id" binding:"required,uuid"`
}

type ProjectResponse struct {
	ProjectID   string    `json:"project_id"`
	ClientOrgID string    `json:"client_org_id"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// Orders
type OrderCreateRequest struct {
	OrderID       string `json:"order_id" binding:"required"`
	ProjectID     string `json:"project_id" binding:"required,uuid"`
	SupplierOrgID string `json:"supplier_org_id" binding:"required,uuid"`
}

type OrderResponse struct {
	OrderID       string    `json:"order_id"`
	ProjectID     string    `json:"project_id"`
	SupplierOrgID string    `json:"supplier_org_id"`
	CreatedBy     string    `json:"created_by_user_id"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type OrderItemsUploadResponse struct {
	Message       string          `json:"message"`
	ImportedItems []OrderItemInfo `json:"imported_items"`
}

type OrderItemInfo struct {
	OrderItemID string `json:"order_item_id"`
	OrderID     string `json:"order_id"`
	PanelTypeID string `json:"panel_type_id"`
	Quantity    int    `json:"quantity"`
}

type OrderStatusResponse struct {
	OrderID   string               `json:"order_id"`
	Status    string               `json:"status"`
	Shipments []ShipmentStatusInfo `json:"shipments"`
}

type ShipmentStatusInfo struct {
	ShipmentID     string `json:"shipment_id"`
	Status         string `json:"status"`
	TotalPanels    int    `json:"total_panels"`
	ReceivedCount  int    `json:"received_count"`
	InstalledCount int    `json:"installed_count"`
}

// Shipments
type ShipmentCreateRequest struct {
	OrderID      string `json:"order_id" binding:"required"`
	TargetTeamID string `json:"target_team_id" binding:"required,uuid"`
}

type ShipmentResponse struct {
	ShipmentID   string    `json:"shipment_id"`
	OrderID      string    `json:"order_id"`
	TargetTeamID string    `json:"target_team_id"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// Panels
type PanelBulkCreateRequest struct {
	ShipmentID    string `json:"shipment_id" binding:"required,uuid"`
	PanelTypeID   string `json:"panel_type_id" binding:"required"`
	Quantity      int    `json:"quantity" binding:"required,min=1,max=1000"`
	PanelIDPrefix string `json:"panel_id_prefix" binding:"required"`
}

type PanelReceiveRequest struct {
	PanelID string `json:"panel_id" binding:"required"`
}

type PanelResponse struct {
	PanelID     string     `json:"panel_id"`
	ShipmentID  string     `json:"shipment_id"`
	PanelTypeID string     `json:"panel_type_id"`
	Status      string     `json:"status"`
	ReceivedAt  *time.Time `json:"received_at,omitempty"`
	ReceivedBy  *string    `json:"received_by_user_id,omitempty"`
	InstalledAt *time.Time `json:"installed_at,omitempty"`
	InstalledBy *string    `json:"installed_by_user_id,omitempty"`
}

type PanelBulkCreateResponse struct {
	GeneratedCount int      `json:"generated_count"`
	PanelIDs       []string `json:"panel_ids"`
}

// Admin
type AdminCreateOrganizationRequest struct {
	Name        string           `json:"name" binding:"required"`
	Type        OrganizationType `json:"type" binding:"required"`
	ParentOrgID *string          `json:"parent_org_id"`
}

type AdminCreateUserRequest struct {
	OrgID    string   `json:"org_id" binding:"required,uuid"`
	Username string   `json:"username" binding:"required"`
	Password string   `json:"password" binding:"required"`
	Role     UserRole `json:"role" binding:"required"`
}

type OrganizationResponse struct {
	OrgID       string           `json:"org_id"`
	Name        string           `json:"name"`
	Type        OrganizationType `json:"type"`
	ParentOrgID *string          `json:"parent_org_id"`
	CreatedAt   time.Time        `json:"created_at"`
}

type UserResponse struct {
	UserID    string    `json:"user_id"`
	OrgID     string    `json:"org_id"`
	Username  string    `json:"username"`
	Role      UserRole  `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}
