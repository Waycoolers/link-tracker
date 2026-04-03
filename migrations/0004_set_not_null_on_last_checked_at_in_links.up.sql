alter table links
    alter column last_checked_at set not null;

alter table links
    alter column last_checked_at set default now();