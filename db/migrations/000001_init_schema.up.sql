-- ENUM types
CREATE TYPE org_type AS ENUM ('Client','Supplier','Team');
CREATE TYPE user_role AS ENUM ('Admin','Manager','Worker');
CREATE TYPE project_status AS ENUM ('Active','Completed');
CREATE TYPE order_status AS ENUM ('Pending','Processing','Shipped','Completed');
CREATE TYPE shipment_status AS ENUM ('Preparing','In-Transit','Delivered');
CREATE TYPE panel_status AS ENUM ('Produced','Shipped','Received','Installed');

-- Organizations
CREATE TABLE organizations (
    org_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    type org_type NOT NULL,
    parent_org_id UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (parent_org_id) REFERENCES organizations(org_id) ON DELETE SET NULL
);

-- Users
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id UUID NOT NULL,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role user_role NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

-- Projects
CREATE TABLE projects (
    project_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_org_id UUID NOT NULL,
    name VARCHAR(100) NOT NULL,
    status project_status DEFAULT 'Active',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (client_org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

-- Panel types
CREATE TABLE panel_types (
    panel_type_id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT
);

-- Orders
CREATE TABLE orders (
    order_id VARCHAR(50) PRIMARY KEY,
    project_id UUID NOT NULL,
    supplier_org_id UUID NOT NULL,
    created_by_user_id UUID,
    status order_status DEFAULT 'Pending',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (project_id) REFERENCES projects(project_id) ON DELETE CASCADE,
    FOREIGN KEY (supplier_org_id) REFERENCES organizations(org_id) ON DELETE RESTRICT,
    FOREIGN KEY (created_by_user_id) REFERENCES users(user_id) ON DELETE SET NULL
);

CREATE TABLE order_items (
    order_item_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id VARCHAR(50) NOT NULL,
    panel_type_id VARCHAR(50) NOT NULL,
    quantity INT NOT NULL,
    FOREIGN KEY (order_id) REFERENCES orders(order_id) ON DELETE CASCADE,
    FOREIGN KEY (panel_type_id) REFERENCES panel_types(panel_type_id) ON DELETE RESTRICT,
    UNIQUE(order_id, panel_type_id)
);

CREATE TABLE shipments (
    shipment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id VARCHAR(50) NOT NULL,
    target_team_id UUID NOT NULL,
    status shipment_status DEFAULT 'Preparing',
    shipped_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (order_id) REFERENCES orders(order_id) ON DELETE CASCADE,
    FOREIGN KEY (target_team_id) REFERENCES organizations(org_id) ON DELETE RESTRICT
);

CREATE TABLE panels (
    panel_id VARCHAR(50) PRIMARY KEY,
    shipment_id UUID NOT NULL,
    panel_type_id VARCHAR(50) NOT NULL,
    status panel_status DEFAULT 'Produced',
    received_at TIMESTAMPTZ,
    received_by_user_id UUID,
    installed_at TIMESTAMPTZ,
    installed_by_user_id UUID,
    FOREIGN KEY (shipment_id) REFERENCES shipments(shipment_id) ON DELETE CASCADE,
    FOREIGN KEY (panel_type_id) REFERENCES panel_types(panel_type_id) ON DELETE RESTRICT,
    FOREIGN KEY (received_by_user_id) REFERENCES users(user_id) ON DELETE SET NULL,
    FOREIGN KEY (installed_by_user_id) REFERENCES users(user_id) ON DELETE SET NULL
);

-- Indexes
CREATE INDEX idx_users_org_id ON users(org_id);
CREATE INDEX idx_projects_client_org_id ON projects(client_org_id);
CREATE INDEX idx_orders_project_id ON orders(project_id);
CREATE INDEX idx_orders_supplier_org_id ON orders(supplier_org_id);
CREATE INDEX idx_shipments_order_id ON shipments(order_id);
CREATE INDEX idx_shipments_target_team_id ON shipments(target_team_id);
CREATE INDEX idx_panels_shipment_id ON panels(shipment_id);
CREATE INDEX idx_panels_panel_type_id ON panels(panel_type_id);
