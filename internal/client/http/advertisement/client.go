package advertisement

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"

	apiRunner "api-tests-template/internal/helpers/api-runner"
	advertModels "api-tests-template/internal/models/advertisement"
)

func HttpPostAdvertisement(
	t *testing.T,
	token string,
	req advertModels.CreateAdRequest,
) *http.Response {
	r := apiRunner.GetRunner().
		Auth(token).
		Create().
		Post(path.AdvertisementPath)

	if req.Title != nil {
		r = r.MultipartFormData("title", *req.Title)
	}
	if req.Description != nil {
		r = r.MultipartFormData("description", *req.Description)
	}
	if req.Price != nil {
		r = r.MultipartFormData("price", *req.Price)
	}
	if req.Quantity != nil {
		r = r.MultipartFormData("quantity", *req.Quantity)
	}

	if len(req.PhotoPaths) > 0 {
		for _, path := range req.PhotoPaths {
			r = r.MultipartFile("photos", path)
		}
	}

	return r.Expect(t).End().Response
}

func HttpGetAdvertisement(
	t *testing.T,
	token string,
	adID string,
) *http.Response {
	return apiRunner.GetRunner().
		Auth(token).
		Create().
		Get(path.AdvertisementPath).
		Query("id", adID).
		Expect(t).
		End().Response
}

func HttpGetAdvertisements(
	t *testing.T,
	token string,
	title string,
) *http.Response {
	return apiRunner.GetRunner().
		Auth(token).
		Create().
		Get(path.AdvertisementsPath).
		Query("search", title).
		Expect(t).
		End().Response
}

func HttpDeleteAdvertisement(
	t *testing.T,
	token string,
	adID string,
) *http.Response {
	return apiRunner.GetRunner().
		Auth(token).
		Create().
		Delete(path.AdvertisementPath).
		Query("id", adID).
		Expect(t).
		End().Response
}
