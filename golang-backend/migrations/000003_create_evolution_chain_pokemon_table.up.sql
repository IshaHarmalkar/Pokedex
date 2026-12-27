CREATE TABLE evolution_chain_pokemon(
    id BIGINT AUTO_INCREMENT PRIMARY KEY,

    evolution_chain_id BIGINT NOT NULL,
    pokemon_id BIGINT NOT NULL,
    evolves_from_id BIGINT,

    evolution_order INT NOT NULL,

    min_level INT,
    item VARCHAR(100),
    notes TEXT,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT  CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP,


    CONSTRAINT fk_ecp_evolution_chain
        FOREIGN KEY(evolution_chain_id)
        REFERENCES evolution_chains(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_ecp_pokemon
        FOREIGN KEY (pokemon_id)
        REFERENCES pokemon(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_ecp_evolves_from
        FOREIGN KEY(evolves_from_id)
        REFERENCES pokemon(id)
        ON DELETE SET NULL,

    UNIQUE KEY uq_ecp_pokemon(pokemon_id),

    UNIQUE KEY uq_ecp_chain_order(
        evolution_chain_id,
        evolution_order
    ),

    INDEX idx_ecp_evolution_chain (evolution_chain_id),
    INDEX idx_ecp_evolves_from (evolves_from_id)
);