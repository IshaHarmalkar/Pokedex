package models

import "time"


type EvolutionChainPokemon struct {
	ID					int64				`json:"id"`
	EvolutionChainID	int64				`json:"evolution_chain_id"`
	PokemonID           int64				`json:"pokemon_id"`
	EvolvesFromID      *int64				`json:"evolves_from_id"`
	EvolutionOrder      int					`json:"evolution_order"`
	MinLevel			*int				`json:"min_level"`
	Item				*string				`json:"item"`
	Notes				*string				`json:"notes"`

	CreatedAt 			time.Time			`json:"created_at"`
	UpdatedAt			time.Time           `json:"updated_at"`
}