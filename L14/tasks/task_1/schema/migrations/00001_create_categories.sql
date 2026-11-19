-- +goose Up
create table categories (
    id         bigint generated always as identity,
    name       text        not null,
    created_at timestamptz not null default now(),
    constraint pk_categories primary key (id)
);

create unique index uq_categories_name on categories (lower(name));

-- +goose Down
drop table categories;
