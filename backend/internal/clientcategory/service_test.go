//go:build unit

package clientcategory

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/pocket-id/pocket-id/backend/internal/apperror"
	"github.com/pocket-id/pocket-id/backend/internal/common"
	"github.com/pocket-id/pocket-id/backend/internal/dto"
	"github.com/pocket-id/pocket-id/backend/internal/model"
	testutils "github.com/pocket-id/pocket-id/backend/internal/utils/testing"
)

// forEachTestDatabase runs the test on SQLite and Postgres, which store the IDs of categories as different types
func forEachTestDatabase(t *testing.T, test func(t *testing.T, service *Service)) {
	run := func(t *testing.T, db *gorm.DB) {
		require.NoError(t, db.Create([]model.Client{
			{Base: model.Base{ID: "wiki"}, Name: "wiki"},
			{Base: model.Base{ID: "git"}, Name: "Git"},
			{Base: model.Base{ID: "crm"}, Name: "CRM"},
		}).Error)
		test(t, newService(db))
	}
	t.Run("sqlite", func(t *testing.T) {
		run(t, testutils.NewDatabaseForTest(t))
	})
	t.Run("postgres", func(t *testing.T) {
		db := testutils.NewPostgresDatabaseForTest(t)

		// Column types such as DateTime pick their encoding from the configured provider
		previousProvider := common.EnvConfig.DbProvider
		common.EnvConfig.DbProvider = common.DbProviderPostgres
		t.Cleanup(func() {
			common.EnvConfig.DbProvider = previousProvider
		})
		run(t, db)
	})
}

// contents returns the client IDs of every category in the order users see them
func contents(t *testing.T, service *Service) map[string][]string {
	t.Helper()
	categories, err := service.List(t.Context())
	require.NoError(t, err)
	result := make(map[string][]string, len(categories))
	for _, category := range categories {
		ids := []string{}
		for _, client := range category.Clients {
			ids = append(ids, client.ID)
		}
		result[category.Name] = ids
	}
	return result
}

func names(t *testing.T, service *Service) []string {
	t.Helper()
	categories, err := service.List(t.Context())
	require.NoError(t, err)
	result := make([]string, len(categories))
	for i, category := range categories {
		result[i] = category.Name
	}
	return result
}

func TestCategoryClients(t *testing.T) {
	forEachTestDatabase(t, func(t *testing.T, service *Service) {
		engineering, err := service.Create(t.Context(), ClientCategoryUpdateDto{Name: "Engineering", Icon: "server", ClientIDs: &[]string{"wiki", "git"}})
		require.NoError(t, err)
		sales, err := service.Create(t.Context(), ClientCategoryUpdateDto{Name: "Sales", ClientIDs: &[]string{"crm", "wiki"}})
		require.NoError(t, err)

		// A client leaves its category when it joins another one
		require.Equal(t, map[string][]string{"Engineering": {"git"}, "Sales": {"crm", "wiki"}}, contents(t, service))

		// Without client IDs the clients stay
		updated, err := service.Update(t.Context(), sales.ID, dto.Replace(ClientCategoryUpdateDto{Name: "Revenue", Icon: "wallet"}))
		require.NoError(t, err)
		require.Equal(t, "wallet", updated.Icon)
		require.Equal(t, map[string][]string{"Engineering": {"git"}, "Revenue": {"crm", "wiki"}}, contents(t, service))

		// An unknown client changes nothing
		_, err = service.Update(t.Context(), sales.ID, dto.Replace(ClientCategoryUpdateDto{Name: "Broken", ClientIDs: &[]string{"git", "missing"}}))
		require.True(t, apperror.IsCode(err, apperror.CodeNotFound), "got %v", err)
		require.Equal(t, map[string][]string{"Engineering": {"git"}, "Revenue": {"crm", "wiki"}}, contents(t, service))

		// An empty list takes every client out
		_, err = service.Update(t.Context(), engineering.ID, dto.Replace(ClientCategoryUpdateDto{Name: "Engineering", ClientIDs: &[]string{}}))
		require.NoError(t, err)
		require.Empty(t, contents(t, service)["Engineering"])

		// Deleting a category keeps its clients
		require.NoError(t, service.Delete(t.Context(), sales.ID))
		var clients []model.Client
		require.NoError(t, service.db.Find(&clients).Error)
		require.Len(t, clients, 3)
		for _, client := range clients {
			require.Nil(t, client.CategoryId)
		}
		require.True(t, apperror.IsCode(service.Delete(t.Context(), sales.ID), apperror.CodeNotFound))
	})
}

func TestReorder(t *testing.T) {
	forEachTestDatabase(t, func(t *testing.T, service *Service) {
		ids := map[string]string{}
		for _, name := range []string{"A", "B", "C"} {
			category, err := service.Create(t.Context(), ClientCategoryUpdateDto{Name: name})
			require.NoError(t, err)
			ids[name] = category.ID
		}
		require.Equal(t, []string{"A", "B", "C"}, names(t, service))

		require.NoError(t, service.Reorder(t.Context(), []string{ids["C"], ids["A"], ids["B"]}))
		require.Equal(t, []string{"C", "A", "B"}, names(t, service))

		// Categories that aren't listed follow the listed ones
		require.NoError(t, service.Reorder(t.Context(), []string{ids["B"]}))
		require.Equal(t, []string{"B", "C", "A"}, names(t, service))
	})
}
