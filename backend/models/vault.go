package models

type Vault struct {
	BaseModel
	Name string `json:"name"`
	URI  string `json:"uri"`
}

type VaultRequest struct {
	Name string `json:"name"`
	URI  string `json:"uri"`
}
