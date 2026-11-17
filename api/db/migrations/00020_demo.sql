-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION demo_reset() RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
    data_tables text;
BEGIN
    SELECT string_agg(format('%I.%I', schemaname, tablename), ', ')
    INTO data_tables
    FROM pg_tables
    WHERE schemaname = current_schema()
        AND tablename NOT IN ('goose_db_version', 'provinces', 'cities', 'categories', 'spatial_ref_sys');
    EXECUTE 'TRUNCATE ' || data_tables || ' CASCADE';
END;
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION demo_reset();
