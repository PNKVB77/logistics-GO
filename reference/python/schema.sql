-- Схема БД старого проекта (SQLite). Взята из migrate_to_sqlite.py.
-- Таблица Users дополнительно получала колонку must_change_password (см. app.py, _migrate_db).
CREATE TABLE IF NOT EXISTS Users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        login TEXT NOT NULL UNIQUE,
        password_hash TEXT NOT NULL,
        role TEXT NOT NULL CHECK(role IN ('admin','logist','driver')),
        full_name TEXT NOT NULL
    );

    CREATE TABLE IF NOT EXISTS Drivers (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        full_name TEXT NOT NULL,
        phone TEXT,
        license_category TEXT,
        status TEXT NOT NULL DEFAULT 'available',
        rest_until TEXT
    );

    CREATE TABLE IF NOT EXISTS Vehicles (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        brand TEXT NOT NULL,
        model TEXT NOT NULL,
        plate_number TEXT NOT NULL UNIQUE,
        capacity_tons REAL NOT NULL,
        status TEXT NOT NULL DEFAULT 'available',
        min_license TEXT NOT NULL DEFAULT 'B',
        vin TEXT,
        sts TEXT,
        vehicle_type TEXT
    );

    CREATE TABLE IF NOT EXISTS Routes (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        origin TEXT NOT NULL,
        destination TEXT NOT NULL,
        distance_km REAL
    );

    CREATE TABLE IF NOT EXISTS Products (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        volume_ml INTEGER NOT NULL,
        strength_pct REAL NOT NULL,
        weight_per_bottle_kg REAL NOT NULL DEFAULT 1.2,
        category TEXT NOT NULL DEFAULT 'Водка'
    );

    CREATE TABLE IF NOT EXISTS Orders (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        cargo_name TEXT NOT NULL,
        weight_tons REAL NOT NULL,
        order_date TEXT NOT NULL,
        status TEXT NOT NULL DEFAULT 'new',
        route_id INTEGER REFERENCES Routes(id),
        created_by INTEGER REFERENCES Users(id),
        volume_liters REAL,
        bottles_count INTEGER,
        product_id INTEGER REFERENCES Products(id)
    );

    CREATE TABLE IF NOT EXISTS Trips (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        order_id INTEGER NOT NULL REFERENCES Orders(id),
        driver_id INTEGER REFERENCES Drivers(id),
        vehicle_id INTEGER REFERENCES Vehicles(id),
        trip_date TEXT NOT NULL,
        status TEXT NOT NULL DEFAULT 'assigned',
        notes TEXT,
        started_at TEXT,
        estimated_hours REAL,
        scheduled_start TEXT
    );
