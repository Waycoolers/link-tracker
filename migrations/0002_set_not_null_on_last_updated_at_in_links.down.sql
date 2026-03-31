alter table links
    alter column last_updated_at drop not null;

alter table links
    alter column last_updated_at drop default;