DROP TRIGGER IF EXISTS users_test_account_immutable_credentials ON users;
DROP FUNCTION IF EXISTS prevent_test_account_credential_changes();
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
ALTER TABLE users DROP COLUMN IF EXISTS role;
