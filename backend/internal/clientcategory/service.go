package clientcategory

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/pocket-id/pocket-id/backend/internal/apperror"
	"github.com/pocket-id/pocket-id/backend/internal/dto"
	"github.com/pocket-id/pocket-id/backend/internal/model"
)

type Service struct {
	db *gorm.DB
}

func newService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// withClients loads the clients of the categories by name
func withClients(db *gorm.DB) *gorm.DB {
	return db.Preload("Clients", func(db *gorm.DB) *gorm.DB {
		return db.Order("LOWER(clients.name), clients.id")
	})
}

// List returns every category in the order the admin arranged them
func (s *Service) List(ctx context.Context) ([]model.ClientCategory, error) {
	var categories []model.ClientCategory
	err := withClients(s.db.WithContext(ctx)).
		Order("position, created_at, id").
		Find(&categories).
		Error
	return categories, err
}

func (s *Service) Create(ctx context.Context, input ClientCategoryUpdateDto) (model.ClientCategory, error) {
	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		tx.Rollback()
	}()

	// A new category goes to the end of the list
	var position int
	err := tx.Model(&model.ClientCategory{}).Select("COALESCE(MAX(position) + 1, 0)").Scan(&position).Error
	if err != nil {
		return model.ClientCategory{}, err
	}

	category := model.ClientCategory{Name: input.Name, Icon: input.Icon, Position: position}
	err = tx.Create(&category).Error
	if err != nil {
		return model.ClientCategory{}, err
	}

	return s.saveClients(tx, category.ID, input.ClientIDs)
}

func (s *Service) Update(ctx context.Context, id string, update dto.Update[ClientCategoryUpdateDto]) (model.ClientCategory, error) {
	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		tx.Rollback()
	}()

	// Lock the category and compute the update from it, so a PATCH merges onto the state it saves over
	var category model.ClientCategory
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&category, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ClientCategory{}, apperror.NotFound("Client category")
	} else if err != nil {
		return model.ClientCategory{}, err
	}
	input, err := update(category)
	if err != nil {
		return model.ClientCategory{}, err
	}

	err = tx.Model(&category).
		Select("Name", "Icon").
		Updates(model.ClientCategory{Name: input.Name, Icon: input.Icon}).
		Error
	if err != nil {
		return model.ClientCategory{}, err
	}

	return s.saveClients(tx, category.ID, input.ClientIDs)
}

// saveClients makes the given clients the only ones in the category, commits and returns the saved category
// A client is in one category at most, so it leaves the one it was in before
func (s *Service) saveClients(tx *gorm.DB, id string, clientIDs *[]string) (model.ClientCategory, error) {
	if clientIDs != nil {
		err := tx.Model(&model.Client{}).Where("category_id = ?", id).Update("category_id", nil).Error
		if err != nil {
			return model.ClientCategory{}, err
		}

		if len(*clientIDs) > 0 {
			result := tx.Model(&model.Client{}).Where("id IN ?", *clientIDs).Update("category_id", id)
			if result.Error != nil {
				return model.ClientCategory{}, result.Error
			}
			if result.RowsAffected != int64(len(*clientIDs)) {
				return model.ClientCategory{}, apperror.NotFound("Client")
			}
		}
	}

	var category model.ClientCategory
	err := withClients(tx).First(&category, "id = ?", id).Error
	if err != nil {
		return model.ClientCategory{}, err
	}
	return category, tx.Commit().Error
}

// Reorder puts the categories in the given order
// A category that isn't listed, because another admin just added it, keeps its place behind the listed ones
func (s *Service) Reorder(ctx context.Context, ids []string) error {
	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		tx.Rollback()
	}()

	var current []string
	err := tx.Model(&model.ClientCategory{}).Order("position, created_at, id").Pluck("id", &current).Error
	if err != nil {
		return err
	}

	listed := make(map[string]int, len(ids))
	for i, id := range ids {
		listed[id] = i
	}
	next := len(ids)
	for _, id := range current {
		position, ok := listed[id]
		if !ok {
			position = next
			next++
		}
		err = tx.Model(&model.ClientCategory{}).Where("id = ?", id).Update("position", position).Error
		if err != nil {
			return err
		}
	}

	return tx.Commit().Error
}

// Delete removes the category, whose clients stay and are in no category afterwards
func (s *Service) Delete(ctx context.Context, id string) error {
	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		tx.Rollback()
	}()

	err := tx.Model(&model.Client{}).Where("category_id = ?", id).Update("category_id", nil).Error
	if err != nil {
		return err
	}
	result := tx.Delete(&model.ClientCategory{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("Client category")
	}
	return tx.Commit().Error
}
