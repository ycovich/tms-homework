-- +goose Up
create index idx_products_category on products (category_id);
create index idx_stock_audit_product_created on stock_audit (product_id, created_at desc);

-- +goose Down
drop index idx_stock_audit_product_created;
drop index idx_products_category;
