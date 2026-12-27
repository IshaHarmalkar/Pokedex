package models

import "time"

type Pokemon struct {
	ID                 int64          `json:"id"`
	Name               string         `json:"name"`
	PokedexNumber      int            `json:"pokedex_number"`
	Types              []string       `json:"types"`
	Stats              map[string]int `json:"stats"`
	SpriteURL          *string        `json:"sprite_url"`
	OfficialArtworkURL *string        `json:"official_artwork_url"`
	Description        *string        `json:"description"`
	Height             *float64        `json:"height"`
	Weight             *float64        `json:"weight"`
	BaseExperience     int            `json:"base_experience"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func(p *Pokemon) GetStat(statName string) int {
	if value, exists := p.Stats[statName]; exists {
		return value
	}

	return 0
}


func (p *Pokemon) HasType(pokemonType string) bool {
	for _, t := range p.Types{
		if t == pokemonType{
			return true
		}
	}

	return false
}

func (p *Pokemon) GetTotalStats() int {
	total := 0
	
	for _, stat := range p.Stats {
		total += stat
	}

	return total
}