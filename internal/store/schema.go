package store

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id 			  INTEGER PRIMARY KEY,
	email 		  TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	is_admin 	  INTEGER NOT NULL DEFAULT 0,
	confirmed 	  INTEGER NOT NULL DEFAULT 0,
	confirm_code  TEXT,
	reset_code 	  TEXT,
	created_at 	  TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sessions (
	token	   TEXT PRIMARY KEY,
	user_id	   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
	id			INTEGER PRIMARY KEY,
	reference	TEXT NOT NULL UNIQUE, -- PDT-XXXXXX
	name		TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	category	TEXT NOT NULL,
	price_ht	INTEGER NOT NULL CHECK (price_ht >= 0),
	tva_bp		INTEGER NOT NULL DEFAULT 2000 CHECK (tva_bp >= 0),
	active		INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)), -- 0 = désindexé du catalogue
	created_at	TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS carts (
	id		   INTEGER PRIMARY KEY,
	reference  TEXT NOT NULL UNIQUE, -- BSK-XXXXXX
	user_id	   INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
	created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cart_items (
	cart_id	   INTEGER NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
	product_id INTEGER NOT NULL REFERENCES products(id),
	quantity   INTEGER NOT NULL CHECK (quantity > 0),
	PRIMARY KEY (cart_id, product_id)
);

CREATE TABLE IF NOT EXISTS orders (
	id		   INTEGER PRIMARY KEY,
	reference  TEXT NOT NULL UNIQUE, -- CMD-XXXXXX
	user_id	   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	status	   TEXT NOT NULL DEFAULT 'pending',
	cancel_reason  TEXT, -- obligatoire quand status = 'cancelled'
	cart_id	   INTEGER REFERENCES carts(id) ON DELETE SET NULL,
	payment_id INTEGER UNIQUE REFERENCES payments(id) ON DELETE SET NULL,
	created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS payments (
	id		   INTEGER PRIMARY KEY,
	order_id   INTEGER NOT NULL UNIQUE REFERENCES orders(id) ON DELETE CASCADE,
	cart_id	   INTEGER REFERENCES carts(id) ON DELETE SET NULL,
	card_last4 TEXT NOT NULL,
	card_exp   TEXT NOT NULL, -- MM/AA
	amount	   INTEGER NOT NULL CHECK (amount >= 0),
	paid_at	   TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS order_items (
	id			   INTEGER PRIMARY KEY,
	order_id	   INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
	product_id	   INTEGER NOT NULL REFERENCES products(id),
	quantity	   INTEGER NOT NULL CHECK (quantity > 0),
	unit_price_ttc INTEGER NOT NULL CHECK (unit_price_ttc >= 0),
	UNIQUE (order_id, product_id)
);
`
