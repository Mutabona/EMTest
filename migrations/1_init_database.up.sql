CREATE TABLE IF NOT EXISTS subscriptions(
    id uuid primary key,
    userID uuid not null,
    subscription_name varchar not null,
    price integer not null,
    start_date date not null,
    end_date date,
    createdAt timestamp not null,
    deleted boolean not null,
    deletedAt timestamp
);

