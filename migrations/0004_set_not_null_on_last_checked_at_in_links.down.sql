alter table links
    alter column last_checked_at drop not null;

alter table links
    alter column last_checked_at drop default;