package models

import "time"

type EvolutionChain struct {	
	ID			int64						`json:"id"`
	Name		string						`json:"name"`
	Stages		[]EvolutionChainPokemon		`json:"stages,omitempty"`

	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}


