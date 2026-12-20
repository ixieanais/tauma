package models

type Config struct {
	ActiveVault *Vault  `json:"activeVault"`
	Vaults      []Vault `json:"vaults"`
}
