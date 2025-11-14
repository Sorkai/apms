DROP INDEX IF EXISTS idx_panels_panel_type_id;
DROP INDEX IF EXISTS idx_panels_shipment_id;
DROP INDEX IF EXISTS idx_shipments_target_team_id;
DROP INDEX IF EXISTS idx_shipments_order_id;
DROP INDEX IF EXISTS idx_orders_supplier_org_id;
DROP INDEX IF EXISTS idx_orders_project_id;
DROP INDEX IF EXISTS idx_projects_client_org_id;
DROP INDEX IF EXISTS idx_users_org_id;

DROP TABLE IF EXISTS panels;
DROP TABLE IF EXISTS shipments;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS panel_types;
DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS organizations;

DROP TYPE IF EXISTS panel_status;
DROP TYPE IF EXISTS shipment_status;
DROP TYPE IF EXISTS order_status;
DROP TYPE IF EXISTS project_status;
DROP TYPE IF EXISTS user_role;
DROP TYPE IF EXISTS org_type;
