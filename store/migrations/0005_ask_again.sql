-- +goose Up
-- Songs nothing was found for before YouTube was asked too.
DELETE FROM lyrics WHERE lyrics IS NULL;

-- +goose Down
SELECT 1;
