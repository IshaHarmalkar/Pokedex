CREATE TABLE pokemon (
    id BIGINT AUTO_INCREMENT  PRIMARY KEY,

    name VARCHAR(100)  NOT NULL,
    pokedex_number INT  NOT NULL UNIQUE,

    types JSON NOT NULL,
    stats JSON NOT NULL,

    sprite_url VARCHAR(500),
    official_artwork_url VARCHAR(500),
    description TEXT,

    height DECIMAL(5, 2),
    weight DECIMAL(6, 2),

    base_experience INT NOT NULL DEFAULT 0,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP,

    INDEX idx_pokemon_name(name)
);