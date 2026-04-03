alter table links
    add last_updated_at timestamp with time zone default now() not null;