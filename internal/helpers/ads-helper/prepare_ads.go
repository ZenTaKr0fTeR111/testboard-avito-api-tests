package adshelper

import (
	"fmt"
	"net/http"
	"testing"

	"api-tests-template/internal/managers/advertisement"
	"api-tests-template/internal/utils"

	advertModels "api-tests-template/internal/models/advertisement"
)

// Создаёт объявления в количестве count и автоматически удаляет их после теста.
func PrepareAdsForTest(t *testing.T, token string, count int) []advertModels.AdResponse {
	ads := make([]advertModels.AdResponse, 0, count)

	for i := range count {
		req := advertModels.CreateAdRequest{
			Title:       utils.PtrString(fmt.Sprintf("Test Ad %d", i)),
			Description: utils.PtrString("Описание"),
			Price:       utils.PtrString("1"),
			Quantity:    utils.PtrString("1"),
			PhotoPaths: []string{
				utils.GetTestDataFile("testPhoto1.webp"),
			},
		}

		ad := advertisement.CreateAndParseAdvertisement(
			t,
			token,
			req,
			http.StatusCreated,
		)

		ads = append(ads, ad)
	}

	t.Cleanup(func() {
		for _, ad := range ads {
			advertisement.DeleteAdvertisement(
				t,
				token,
				ad.Id,
				http.StatusNoContent,
			)
		}
	})

	return ads
}
