ALTER TABLE users
    ADD COLUMN role TEXT NOT NULL DEFAULT 'user',
    ADD CONSTRAINT users_role_check CHECK (role IN ('user', 'admin', 'test'));

CREATE FUNCTION prevent_test_account_credential_changes() RETURNS trigger AS $$
BEGIN
    IF OLD.role = 'test' AND (
        NEW.email IS DISTINCT FROM OLD.email OR
        NEW.password IS DISTINCT FROM OLD.password OR
        NEW.role IS DISTINCT FROM OLD.role
    ) THEN
        RAISE EXCEPTION 'test account email, password, and role are immutable'
            USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_test_account_immutable_credentials
    BEFORE UPDATE OF email, password, role ON users
    FOR EACH ROW
    EXECUTE FUNCTION prevent_test_account_credential_changes();
