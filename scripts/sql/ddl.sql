CREATE DATABASE  wallet_eth;
-- CREATE DATABASE  wallet_sol;
-- CREATE DATABASE  wallet_sui;



-- address_tab_id_seq definition

-- DROP SEQUENCE address_tab_id_seq;

CREATE SEQUENCE address_tab_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;


-- ata_tab_id_seq definition

-- DROP SEQUENCE ata_tab_id_seq;

CREATE SEQUENCE ata_tab_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;


-- balance_tab_id_seq definition

-- DROP SEQUENCE balance_tab_id_seq;

CREATE SEQUENCE balance_tab_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;


-- token_tab_id_seq definition

-- DROP SEQUENCE token_tab_id_seq;

CREATE SEQUENCE token_tab_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;


-- transaction_raw_tab_id_seq definition

-- DROP SEQUENCE transaction_raw_tab_id_seq;

CREATE SEQUENCE transaction_raw_tab_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;


-- transaction_tab_id_seq definition

-- DROP SEQUENCE transaction_tab_id_seq;

CREATE SEQUENCE transaction_tab_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;


-- address_tab definition

-- Drop table

-- DROP TABLE address_tab;


CREATE TABLE address_tab (
	id int8 DEFAULT nextval('address_tab_id_seq'::regclass) NOT NULL,
	address varchar NOT NULL,
	address_type varchar DEFAULT 'eoa'::character varying NOT NULL,
	public_key varchar NOT NULL,
	create_time timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	fee_deposit_status varchar DEFAULT ''::character varying NOT NULL,
	CONSTRAINT addresse_tab_address_key UNIQUE (address),
	CONSTRAINT addresse_tab_address_type_check CHECK (((address_type)::text = ANY (ARRAY['eoa'::text, 'collect'::text, 'withdraw'::text, 'fee'::text, 'cold'::text]))) NOT VALID,
	CONSTRAINT addresse_tab_pkey PRIMARY KEY (id)
);
CREATE INDEX idx_address_tab_address ON address_tab USING btree (address);
CREATE INDEX idx_address_tab_address_type ON address_tab USING btree (address_type);

-- balance_tab definition

-- Drop table

-- DROP TABLE balance_tab;

CREATE TABLE balance_tab (
	id bigserial NOT NULL,
	address varchar NOT NULL,
	token_address varchar NOT NULL,
	address_type bpchar(10) DEFAULT 'eoa'::bpchar NOT NULL,
	balance numeric(78) DEFAULT 0 NOT NULL,
	lock_balance numeric(78) DEFAULT 0 NOT NULL,
	create_time timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	update_time timestamp NULL,
	CONSTRAINT balance_tab_address_token_address_key UNIQUE (address, token_address),
	CONSTRAINT balance_tab_address_type_check CHECK ((address_type = ANY (ARRAY['eoa'::bpchar, 'collect'::bpchar, 'withdraw'::bpchar, 'fee'::bpchar, 'cold'::bpchar]))) NOT VALID,
	CONSTRAINT balance_tab_balance_check CHECK ((balance >= (0)::numeric)),
	CONSTRAINT balance_tab_pkey PRIMARY KEY (id)
);
CREATE INDEX idx_balance_tab_address ON balance_tab USING btree (address);
CREATE INDEX idx_balance_tab_address_type ON balance_tab USING btree (address_type);
CREATE INDEX idx_balance_tab_token_address ON balance_tab USING btree (token_address);

-- block_tab definition

-- Drop table

-- DROP TABLE block_tab;

CREATE TABLE block_tab (
	hash varchar NOT NULL,
	parent_hash varchar NOT NULL,
	block_number int8 NOT NULL,
	"timestamp" int8 NOT NULL,
	create_time timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	CONSTRAINT block_tab_block_number_check CHECK ((block_number > 0)),
	CONSTRAINT block_tab_block_number_key UNIQUE (block_number),
	CONSTRAINT block_tab_parent_hash_key UNIQUE (parent_hash),
	CONSTRAINT block_tab_pkey PRIMARY KEY (hash),
	CONSTRAINT block_tab_timestamp_check CHECK (("timestamp" > 0))
);
CREATE INDEX idx_block_tab_block_number ON block_tab USING btree (block_number);
CREATE INDEX idx_block_tab_timestamp ON block_tab USING btree ("timestamp");


-- token_tab definition

-- Drop table

-- DROP TABLE token_tab;

CREATE TABLE token_tab (
	id bigserial NOT NULL,
	token_address varchar NOT NULL,
	decimals int2 DEFAULT 18 NOT NULL,
	token_name varchar NOT NULL,
	collect_threshold numeric(78) DEFAULT 0 NOT NULL,
	create_time timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	update_time timestamp NULL,
	token_symbol varchar DEFAULT ''::character varying NOT NULL,
	CONSTRAINT token_tab_pkey PRIMARY KEY (id),
	CONSTRAINT token_tab_token_address_key UNIQUE (token_address)
);
CREATE INDEX token_tab_token_address ON token_tab USING btree (token_address);

-- transaction_raw_tab definition

-- Drop table

-- DROP TABLE transaction_raw_tab;

CREATE TABLE transaction_raw_tab (
	id bigserial NOT NULL,
	from_address varchar NOT NULL,
	to_address varchar NOT NULL,
	token_address varchar NOT NULL,
	amount numeric(78) NOT NULL,
	gas_limit int4 NOT NULL,
	max_fee_per_gas numeric(78) NOT NULL,
	max_priority_fee_per_gas numeric(78) NOT NULL,
	tx_sign_hex varchar NOT NULL,
	status varchar NOT NULL,
	tx_type varchar NOT NULL,
	block_hash varchar NOT NULL,
	block_number int8 NOT NULL,
	hash varchar NOT NULL,
	create_time timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	update_time timestamp NULL,
	address_id int8 DEFAULT 0 NOT NULL,
	CONSTRAINT transaction_raw_tab_pkey PRIMARY KEY (id)
);
CREATE INDEX transaction_raw_tab_address_id_idx ON transaction_raw_tab USING btree (address_id);
CREATE INDEX transaction_raw_tab_from_address ON transaction_raw_tab USING btree (from_address);
CREATE INDEX transaction_raw_tab_hash ON transaction_raw_tab USING btree (hash);
CREATE INDEX transaction_raw_tab_to_address ON transaction_raw_tab USING btree (to_address);

-- transaction_tab definition

-- Drop table

-- DROP TABLE transaction_tab;

CREATE TABLE transaction_tab (
	id bigserial NOT NULL,
	block_hash varchar NOT NULL,
	block_number int8 NOT NULL,
	hash varchar NOT NULL,
	from_address varchar NOT NULL,
	to_address varchar NOT NULL,
	token_address varchar NOT NULL,
	fee numeric(78) NOT NULL,
	amount numeric(78) NOT NULL,
	status int4 NOT NULL,
	tx_type varchar NOT NULL,
	create_time timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	update_time timestamp NULL,
	CONSTRAINT transaction_tab_block_number_check CHECK ((block_number > 0)),
	CONSTRAINT transaction_tab_hash_key UNIQUE (hash),
	CONSTRAINT transaction_tab_pkey PRIMARY KEY (id)
);
CREATE INDEX transaction_tab_hash ON transaction_tab USING btree (hash);
-- ata_tab definition

-- Drop table

-- DROP TABLE ata_tab;

CREATE TABLE ata_tab (
	id bigserial NOT NULL,
	ata varchar NOT NULL,
	token_address varchar NOT NULL,
	create_time timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	address varchar NOT NULL,
	CONSTRAINT ata_tab_pk PRIMARY KEY (id),
	CONSTRAINT ata_tab_unique UNIQUE (ata)
);
CREATE INDEX ata_tab_address_idx ON ata_tab USING btree (address);

