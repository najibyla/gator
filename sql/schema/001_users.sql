-- Les annotations de sens de migration ci-dessous sont sensibles a la
-- casse et obligatoires : elles decoupent le fichier en deux. Attention,
-- goose analyse TOUT commentaire SQL qui les contient, y compris dans
-- une phrase explicative.

-- +goose Up
CREATE TABLE users (
    id         UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    name       TEXT      NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE users;
