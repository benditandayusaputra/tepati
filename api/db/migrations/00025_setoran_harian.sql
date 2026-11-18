-- +goose Up
ALTER TABLE agreements DROP CONSTRAINT agreements_schedule_known;
ALTER TABLE agreements
    ADD COLUMN settlement_cutoff_minute integer,
    ADD CONSTRAINT agreements_schedule_known CHECK (settlement_schedule IN ('ON_COUNT', 'DAILY', 'WEEKLY', 'MONTHLY')),
    ADD CONSTRAINT agreements_daily_cutoff CHECK (
        (settlement_schedule = 'DAILY') = (settlement_cutoff_minute IS NOT NULL)
        AND (settlement_cutoff_minute IS NULL OR (settlement_cutoff_minute BETWEEN 0 AND 1380 AND settlement_cutoff_minute % 60 = 0))
    );

ALTER TABLE proposal_revisions
    ADD COLUMN settlement_cutoff_minute integer,
    ADD CONSTRAINT proposal_revisions_daily_cutoff CHECK (
        (settlement_schedule = 'DAILY') = (settlement_cutoff_minute IS NOT NULL)
        AND (settlement_cutoff_minute IS NULL OR (settlement_cutoff_minute BETWEEN 0 AND 1380 AND settlement_cutoff_minute % 60 = 0))
    );

ALTER TABLE settlements DROP CONSTRAINT settlements_schedule_known;
ALTER TABLE settlements
    ADD CONSTRAINT settlements_schedule_known CHECK (schedule IN ('ON_COUNT', 'DAILY', 'WEEKLY', 'MONTHLY'));

-- +goose Down
ALTER TABLE settlements DROP CONSTRAINT settlements_schedule_known;
ALTER TABLE settlements
    ADD CONSTRAINT settlements_schedule_known CHECK (schedule IN ('ON_COUNT', 'WEEKLY', 'MONTHLY'));
ALTER TABLE proposal_revisions DROP COLUMN settlement_cutoff_minute;
ALTER TABLE agreements DROP CONSTRAINT agreements_schedule_known;
ALTER TABLE agreements DROP COLUMN settlement_cutoff_minute;
ALTER TABLE agreements
    ADD CONSTRAINT agreements_schedule_known CHECK (settlement_schedule IN ('ON_COUNT', 'WEEKLY', 'MONTHLY'));
