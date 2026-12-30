package clientcategory

import (
	"github.com/gin-gonic/gin"

	"github.com/pocket-id/pocket-id/backend/internal/dto"
	"github.com/pocket-id/pocket-id/backend/internal/model"
)

type handler struct {
	service *Service
}

func (h *handler) list(c *gin.Context) ([]ClientCategoryDto, error) {
	categories, err := h.service.List(c.Request.Context())
	if err != nil {
		return nil, err
	}

	dtos := make([]ClientCategoryDto, len(categories))
	for i, category := range categories {
		dtos[i], err = toDto(category)
		if err != nil {
			return nil, err
		}
	}
	return dtos, nil
}

func (h *handler) create(c *gin.Context, input ClientCategoryUpdateDto) (ClientCategoryDto, error) {
	category, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		return ClientCategoryDto{}, err
	}
	return toDto(category)
}

func (h *handler) update(c *gin.Context, update dto.Update[ClientCategoryUpdateDto]) (ClientCategoryDto, error) {
	category, err := h.service.Update(c.Request.Context(), c.Param("id"), update)
	if err != nil {
		return ClientCategoryDto{}, err
	}
	return toDto(category)
}

func (h *handler) reorder(c *gin.Context, input ClientCategoryOrderDto) error {
	return h.service.Reorder(c.Request.Context(), input.IDs)
}

func (h *handler) delete(c *gin.Context) error {
	return h.service.Delete(c.Request.Context(), c.Param("id"))
}

func toDto(category model.ClientCategory) (ClientCategoryDto, error) {
	// An empty category is an empty list instead of null
	clients := make([]dto.ClientMetaDataDto, 0, len(category.Clients))
	err := dto.MapStructList(category.Clients, &clients)
	return ClientCategoryDto{
		ID:        category.ID,
		CreatedAt: category.CreatedAt,
		Name:      category.Name,
		Icon:      category.Icon,
		Clients:   clients,
	}, err
}
