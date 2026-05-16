CREATE SCHEMA IF NOT EXISTS creds;

-- Encrypted credential store. encrypted_data holds the
-- (nonce || ciphertext || tag) blob from AES-256-GCM, base64-encoded.
-- key_version and cipher_suite are forward-compatibility metadata for
-- key rotation and algorithm migration; only key_version=1 +
-- cipher_suite='aes-256-gcm' is honoured today.
CREATE TABLE creds.credentials (
    id             TEXT        PRIMARY KEY,
    name           TEXT        NOT NULL UNIQUE,
    type           TEXT        NOT NULL,
    encrypted_data TEXT        NOT NULL,
    key_version    INTEGER     NOT NULL DEFAULT 1,
    cipher_suite   TEXT        NOT NULL DEFAULT 'aes-256-gcm',
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL
);
