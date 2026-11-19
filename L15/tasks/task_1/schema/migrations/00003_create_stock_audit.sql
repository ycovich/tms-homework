-- +goose Up
create table stock_audit (
    id          bigint generated always as identity,
    product_id  bigint      not null,
    type        text        not null,
    delta       integer     not null,
    stock_after integer     not null,
    created_at  timestamptz not null default now(),
    constraint pk_stock_audit primary key (id),
    constraint fk_stock_audit_product foreign key (product_id) references products (id) on delete cascade,
    constraint ck_stock_audit_delta_non_zero check (delta <> 0),
    constraint ck_stock_audit_type check (type in ('receipt', 'write_off', 'correction'))
);

create index idx_stock_audit_product_created on stock_audit (product_id, created_at desc);
