package clientcategory

import (
	"github.com/pocket-id/pocket-id/backend/internal/dto"
	datatype "github.com/pocket-id/pocket-id/backend/internal/model/types"
)

type ClientCategoryDto struct {
	ID        string                  `json:"id"`
	CreatedAt datatype.DateTime       `json:"createdAt"`
	Name      string                  `json:"name"`
	Icon      string                  `json:"icon"`
	Clients   []dto.ClientMetaDataDto `json:"clients"`
}

type ClientCategoryUpdateDto struct {
	Name string `json:"name" binding:"required,max=50" unorm:"nfc"`
	Icon string `json:"icon" binding:"max=64"`
	// ClientIDs replaces the clients in the category, and leaves them as they are when it is missing
	ClientIDs *[]string `json:"clientIds" binding:"omitempty,max=1000,unique"`
}

type ClientCategoryOrderDto struct {
	IDs []string `json:"ids" binding:"required,max=1000,unique"`
}
