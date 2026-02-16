package photos

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"

	apiRunner "api-tests-template/internal/helpers/api-runner"
)

func HttpGetAdvertisementPhotos(
	t *testing.T,
	token string,
	adID string,
) *http.Response {
	return apiRunner.GetRunner().
		Auth(token).
		Create().
		Get(path.AdvertisementPhotosPath(adID)).
		Expect(t).
		End().Response
}
