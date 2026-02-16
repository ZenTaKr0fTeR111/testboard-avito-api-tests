package photos

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/photos"
	advertModels "api-tests-template/internal/models/advertisement"
)

func GetAdvertisementPhotos(
	t *testing.T,
	token string,
	adID string,
	expectedStatus int,
) []byte {
	rawResp := photos.HttpGetAdvertisementPhotos(t, token, adID)

	require.Equal(t, expectedStatus, rawResp.StatusCode)

	bodyBytes, err := io.ReadAll(rawResp.Body)
	require.NoError(t, err)

	return bodyBytes
}

func GetAdvertisementPhotosParsed(
	t *testing.T,
	token string,
	adID string,
	expectedStatus int,
) []advertModels.AdPhoto {
	body := GetAdvertisementPhotos(t, token, adID, expectedStatus)

	// Если ожидаем ошибку — возвращаем пустой массив
	if expectedStatus >= 400 {
		return nil
	}

	var photos []advertModels.AdPhoto
	err := json.Unmarshal(body, &photos)
	require.NoError(t, err, "Ошибка парсинга JSON массива фото")

	return photos
}
