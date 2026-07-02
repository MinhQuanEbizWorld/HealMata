CREATE TABLE IF NOT EXISTS users (
    userId uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    fullName VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE,
    phone VARCHAR(255) UNIQUE,
    avatarUrl TEXT,
    status VARCHAR(20) DEFAULT 'active',
    firstSetupCompleted BOOLEAN DEFAULT FALSE,
    password TEXT NOT NULL,
    createdAt TIMESTAMP,
    updatedAt TIMESTAMP
)