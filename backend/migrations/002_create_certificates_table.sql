-- Create certificates table based on the database design in docs/db.md

CREATE TABLE certificates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    issuer_id UUID NOT NULL REFERENCES users(id),
    owner_id UUID NOT NULL REFERENCES users(id),
    type VARCHAR(100) NOT NULL,
    content JSONB NOT NULL,
    issued_at DATE NOT NULL,
    blockchain_tx_id VARCHAR(255) NOT NULL UNIQUE,
    block_height BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Add indexes for better performance
CREATE INDEX idx_certificates_issuer_id ON certificates(issuer_id);
CREATE INDEX idx_certificates_owner_id ON certificates(owner_id);
CREATE INDEX idx_certificates_blockchain_tx_id ON certificates(blockchain_tx_id);
CREATE INDEX idx_certificates_created_at ON certificates(created_at);

-- Add comment for documentation
COMMENT ON TABLE certificates IS 'Certificates issued by schools to students';
COMMENT ON COLUMN certificates.issuer_id IS 'ID of the school that issued the certificate';
COMMENT ON COLUMN certificates.owner_id IS 'ID of the student who owns the certificate';
COMMENT ON COLUMN certificates.type IS 'Type of certificate (e.g., diploma, transcript)';
COMMENT ON COLUMN certificates.content IS 'Certificate content stored as JSON';
COMMENT ON COLUMN certificates.blockchain_tx_id IS 'Blockchain transaction ID for verification';
COMMENT ON COLUMN certificates.block_height IS 'Block height where the transaction was recorded';