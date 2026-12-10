CREATE TYPE pricing_type AS ENUM ('area', 'fixed', 'quantity');

CREATE TYPE order_status AS ENUM ('pending', 'assigned', 'in_progress', 'completed', 'cancelled');

CREATE TYPE room_type AS ENUM ('bedroom', 'living_room', 'kitchen', 'bathroom', 'other');

CREATE TYPE user_role AS ENUM ('admin', 'executor', 'user');


CREATE TABLE IF NOT EXISTS accounts (
	id SERIAL PRIMARY KEY,
	email VARCHAR(255) NOT NULL UNIQUE,
	pass_hash VARCHAR(255) NOT NULL,
	role user_role NOT NULL,
	is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS executors (
	id SERIAL PRIMARY KEY,
	account_id INT REFERENCES accounts(id) NOT NULL UNIQUE,
	name VARCHAR(255) NOT NULL,
	last_name VARCHAR(255) NOT NULL,
	phone VARCHAR(255) NOT NULL UNIQUE,
	is_active BOOLEAN NOT NULL DEFAULT TRUE,
	started_at DATE NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	account_id INT REFERENCES accounts(id) NOT NULL UNIQUE,
	name VARCHAR(255) NOT NULL,
	last_name VARCHAR(255) NOT NULL,
	is_active BOOLEAN NOT NULL DEFAULT TRUE,
	phone VARCHAR(255) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS orders (
	id SERIAL PRIMARY KEY,
	user_id INT REFERENCES users(id) NOT NULL,
	executor_id INT REFERENCES executors(id),
	status order_status NOT NULL DEFAULT 'pending',
	address VARCHAR(255) NOT NULL,
	price DECIMAL(10, 2) NOT NULL,
	scheduled_at TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,
	updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,
	CHECK (price >= 0)
);

CREATE TABLE IF NOT EXISTS services (
	id SERIAL PRIMARY KEY,
	name VARCHAR(255) NOT NULL UNIQUE,
	description TEXT NOT NULL,
	pricing_type pricing_type NOT NULL,
	unit_name VARCHAR(255),
	is_active  BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS service_prices (
	id SERIAL PRIMARY KEY,
	service_id INT REFERENCES services(id) NOT NULL,
	min_area DECIMAL(10, 2),
	max_area DECIMAL(10, 2),
	price DECIMAL(10, 2) NOT NULL,
	pricing_type pricing_type NOT NULL,
	is_active BOOLEAN NOT NULL DEFAULT TRUE,
	CHECK (price >= 0),
	CHECK (min_area IS NULL OR min_area > 0),
	CHECK (max_area IS NULL OR max_area >= min_area),
	CHECK ((pricing_type = 'area' AND min_area IS NOT NULL AND max_area IS NOT NULL)
	OR
	(pricing_type IN ('fixed', 'quantity') AND min_area IS NULL AND max_area IS NULL)
	)
);

CREATE TABLE IF NOT EXISTS order_services (
	id SERIAL PRIMARY KEY,
	order_id INT REFERENCES orders(id) NOT NULL,
	service_id INT REFERENCES services(id) NOT NULL,
	room_type room_type,
	area DECIMAL(10, 2),
	quantity INT,
	price DECIMAL(10, 2) NOT NULL,
	CHECK (price >= 0),
	CHECK (quantity IS NULL OR quantity > 0),
	CHECK (area IS NULL OR area > 0)
);

;
