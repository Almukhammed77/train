-- Migration: 001_create_orders.down.sql
DROP TRIGGER IF EXISTS orders_updated_at ON orders;
DROP FUNCTION IF EXISTS update_updated_at();
DROP TABLE IF EXISTS orders;
