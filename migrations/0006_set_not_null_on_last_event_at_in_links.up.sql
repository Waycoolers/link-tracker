alter table links
    alter column last_event_at set not null;

alter table links
    alter column last_event_at set default now();