-- +goose Up
create table products (
    id          bigint generated always as identity,
    category_id bigint      not null,
    name        text        not null,
    description text        not null default '',
    price       bigint      not null,
    stock       integer     not null default 0,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now(),
    constraint pk_products primary key (id),
    constraint fk_products_category foreign key (category_id) references categories (id) on delete restrict,
    constraint ck_products_price_positive check (price > 0),
    constraint ck_products_stock_non_negative check (stock >= 0)
);

create index idx_products_category on products (category_id);
