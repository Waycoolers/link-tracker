alter table links
    alter column last_updated_at set not null;

alter table links
    alter column last_updated_at set default now();