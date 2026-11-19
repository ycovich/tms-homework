-- +goose Up
create table reviews (
    id         uuid        not null,
    product_id bigint      not null,
    author     text        not null,
    rating     smallint    not null,
    comment    text        not null,
    created_at timestamptz not null,
    constraint pk_reviews primary key (id),
    constraint fk_reviews_product foreign key (product_id) references products (id) on delete cascade,
    constraint ck_reviews_rating check (rating between 1 and 5)
);

create index idx_reviews_product_created on reviews (product_id, created_at desc);
