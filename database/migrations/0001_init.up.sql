CREATE TABLE IF NOT EXISTS locations (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE
);

-- Device vendors table
CREATE TABLE IF NOT EXISTS vendors (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    code TEXT NOT NULL UNIQUE
);

-- Device categories table (e.g., Controller, Light, Sensor)
CREATE TABLE IF NOT EXISTS device_categories (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    code TEXT NOT NULL UNIQUE
);

-- Device models table
CREATE TABLE IF NOT EXISTS device_models (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_uuid UUID NOT NULL REFERENCES vendors(uuid),
    category_uuid UUID NOT NULL REFERENCES device_categories(uuid),
    name TEXT NOT NULL,
    model TEXT NOT NULL,
    description TEXT,
    properties JSONB,
    is_added BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE(vendor_uuid, model)
);

CREATE TABLE IF NOT EXISTS nodes (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT UNIQUE NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('node', 'zigbee', 'wifi')) -- 1: node, 2: zigbee, 3: wifi
);

CREATE TABLE IF NOT EXISTS devices (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    location_uuid UUID NOT NULL REFERENCES locations(uuid),
    model_uuid UUID REFERENCES device_models(uuid),
    connection_type TEXT NOT NULL CHECK (connection_type IN ('can','lora','serial','zigbee','wifi')) -- 1: converter; 2: serial; 3: zigbee; 4: wifi
);

CREATE TABLE IF NOT EXISTS converters (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sn TEXT UNIQUE NOT NULL,
    converter_type INTEGER NOT NULL CHECK (converter_type IN (0, 1, 2, 3, 4, 5, 6)),
    can_id INTEGER NOT NULL CHECK (can_id BETWEEN 0 AND 255),
    node_uuid UUID NOT NULL REFERENCES nodes(uuid),
    device_uuid UUID REFERENCES devices(uuid)
);


CREATE TABLE IF NOT EXISTS serials (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    addr INTEGER NOT NULL CHECK (addr BETWEEN 1 AND 255),
    node_uuid UUID NOT NULL REFERENCES nodes(uuid),
    device_uuid UUID REFERENCES devices(uuid),
    UNIQUE(node_uuid, addr)
);

CREATE TABLE IF NOT EXISTS users (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username TEXT NOT NULL,
    password TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS wifi_devices (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT UNIQUE NOT NULL,
    device_uuid UUID NOT NULL REFERENCES devices(uuid)
);

CREATE TABLE IF NOT EXISTS zigbee_devices (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    addr TEXT UNIQUE NOT NULL,
    device_uuid UUID NOT NULL REFERENCES devices(uuid)
);


CREATE TABLE IF NOT EXISTS lines (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_uuid UUID NOT NULL REFERENCES devices(uuid),
    no INTEGER NOT NULL,
    parent_uuid UUID NOT NULL REFERENCES devices(uuid)
);

-- CREATE TABLE IF NOT EXISTS key_types (
--     uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
--     model_uuid UUID REFERENCES device_models(uuid),
--     key_value TEXT NOT NULL,
--     seq INTEGER NOT NULL,
--     name TEXT NOT NULL
-- );

-- CREATE TABLE IF NOT EXISTS key_actions (
--     uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
--     device_uuid UUID NOT NULL REFERENCES devices(uuid),
--     key_type_uuid UUID NOT NULL REFERENCES key_types(uuid),
--     name TEXT NOT NULL,
--     commands JSONB 
-- );


-- 自动化表
CREATE TABLE IF NOT EXISTS automations (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    enabled BOOLEAN NOT NULL,
    trigger JSONB NOT NULL,
    action_sets JSONB NOT NULL
);

CREATE TABLE IF NOT EXISTS shadows (
    device_uuid UUID PRIMARY KEY,
    version BIGINT NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL,
    desired JSONB,
    reported JSONB,
    delta JSONB,
    metadata JSONB
);

-- 场景
CREATE TABLE IF NOT EXISTS scenes (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    action_sets JSONB NOT NULL
);

-- Add indexes for better query performance
CREATE INDEX idx_locations_name ON locations(name);
CREATE INDEX idx_devices_location ON devices(location_uuid);
CREATE INDEX idx_zigbee_devices_device ON zigbee_devices(device_uuid);
CREATE INDEX idx_lines_device ON lines(device_uuid);
CREATE INDEX idx_lines_parent ON lines(parent_uuid);
CREATE INDEX idx_vendors_name ON vendors(name);
CREATE INDEX idx_vendors_code ON vendors(code);
CREATE INDEX idx_device_categories_name ON device_categories(name);
CREATE INDEX idx_device_categories_code ON device_categories(code);
CREATE INDEX idx_device_models_vendor ON device_models(vendor_uuid);
CREATE INDEX idx_device_models_category ON device_models(category_uuid);
CREATE INDEX idx_devices_model ON devices(model_uuid);


