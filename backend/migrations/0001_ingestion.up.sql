-- What the indexer records: original facts only. Projections and reconciliation get their own migrations.

CREATE TABLE deployments (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    chain_id         BIGINT NOT NULL CHECK (chain_id > 0),
    fund_address     BYTEA  NOT NULL CHECK (octet_length(fund_address) = 20),
    token_address    BYTEA  NOT NULL CHECK (octet_length(token_address) = 20),
    treasury_address BYTEA  NOT NULL CHECK (octet_length(treasury_address) = 20),
    start_block      BIGINT NOT NULL CHECK (start_block > 0),
    abi_hash         BYTEA  NOT NULL CHECK (octet_length(abi_hash) = 32),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (chain_id, fund_address)
);

-- Only the blocks the indexer needs: those with logs and those where the cursor has stopped.
-- After a reorg the displaced blocks stay here with canonical = false.
CREATE TABLE blocks (
    deployment_id   BIGINT  NOT NULL REFERENCES deployments (id),
    hash            BYTEA   NOT NULL CHECK (octet_length(hash) = 32),
    parent_hash     BYTEA   NOT NULL CHECK (octet_length(parent_hash) = 32),
    number          BIGINT  NOT NULL CHECK (number >= 0),
    block_timestamp TIMESTAMPTZ NOT NULL,
    canonical       BOOLEAN NOT NULL DEFAULT true,
    PRIMARY KEY (deployment_id, hash)
);

CREATE UNIQUE INDEX blocks_one_canonical_per_number ON blocks (deployment_id, number) WHERE canonical;

-- A log is canonical when its block is: the flag lives only in blocks, so the two cannot disagree.
CREATE TABLE raw_logs (
    id            BIGINT  GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    deployment_id BIGINT  NOT NULL,
    block_hash    BYTEA   NOT NULL,
    tx_hash       BYTEA   NOT NULL CHECK (octet_length(tx_hash) = 32),
    tx_index      INTEGER NOT NULL CHECK (tx_index >= 0),
    log_index     INTEGER NOT NULL CHECK (log_index >= 0),
    address       BYTEA   NOT NULL CHECK (octet_length(address) = 20),
    topics        BYTEA[] NOT NULL CHECK (cardinality(topics) <= 4),
    data          BYTEA   NOT NULL,
    FOREIGN KEY (deployment_id, block_hash) REFERENCES blocks (deployment_id, hash),
    -- log_index counts within the block, so it identifies the log without the transaction hash.
    UNIQUE (deployment_id, block_hash, log_index)
);

-- The cursor: every block up to this one has been read. There is no row until the first batch is saved.
CREATE TABLE sync_state (
    deployment_id BIGINT PRIMARY KEY REFERENCES deployments (id),
    block_hash    BYTEA  NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (deployment_id, block_hash) REFERENCES blocks (deployment_id, hash)
);
