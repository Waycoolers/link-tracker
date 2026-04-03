alter table links
    alter column last_event_at drop not null;

alter table links
    alter column last_event_at drop default;