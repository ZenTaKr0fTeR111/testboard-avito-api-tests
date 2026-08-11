package advertisement

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/advertisement"
	advertModels "api-tests-template/internal/models/advertisement"
)

func CreateAdvertisement(
	t *testing.T,
	token string,
	req advertModels.CreateAdRequest,
	expectedStatusCode int,
) []byte {
	rawResp := advertisement.HttpPostAdvertisement(t, token, req)

	require.Equalf(t, expectedStatusCode, rawResp.StatusCode,
		"HTTP status code должен быть %d", expectedStatusCode)

	bodyBytes, err := io.ReadAll(rawResp.Body)
	require.NoError(t, err, "Ошибка чтения тела ответа")

	return bodyBytes
}

func CreateAndParseAdvertisement(
	t *testing.T,
	token string,
	req advertModels.CreateAdRequest,
	expectedStatusCode int,
) advertModels.AdResponse {
	bodyBytes := CreateAdvertisement(t, token, req, expectedStatusCode)

	// Если ожидаем ошибку — не пытаемся парсить ID
	if expectedStatusCode >= 400 {
		return advertModels.AdResponse{}
	}

	var resp advertModels.AdResponse

	err := json.Unmarshal(bodyBytes, &resp)
	require.NoError(t, err, "Ошибка парсинга JSON ответа")
	require.NotEmpty(t, resp.Id, "id объявления пустой")
	return resp
}

func GetAdvertisementByID(
	t *testing.T,
	token string,
	adID string,
	expectedStatusCode int,
) advertModels.AdResponse {
	rawResp := advertisement.HttpGetAdvertisement(t, token, adID)

	require.Equalf(t, expectedStatusCode, rawResp.StatusCode,
		"HTTP status code должен быть %d", expectedStatusCode)

	bodyBytes, err := io.ReadAll(rawResp.Body)
	require.NoError(t, err, "Ошибка чтения тела ответа")

	if expectedStatusCode >= 400 {
		return advertModels.AdResponse{}
	}

	var resp advertModels.AdResponse
	err = json.Unmarshal(bodyBytes, &resp)
	require.NoError(t, err, "Ошибка парсинга JSON ответа")
	return resp
}

func SearchAdvertisements(
	t *testing.T,
	token string,
	title string,
	expectedStatusCode int,
) advertModels.SearchResponse {
	rawResp := advertisement.HttpGetAdvertisements(t, token, title)

	require.Equalf(t, expectedStatusCode, rawResp.StatusCode,
		"HTTP status code должен быть %d", expectedStatusCode)

	bodyBytes, err := io.ReadAll(rawResp.Body)
	require.NoError(t, err, "Ошибка чтения тела ответа")

	if expectedStatusCode >= 400 {
		return advertModels.SearchResponse{}
	}

	var resp advertModels.SearchResponse
	err = json.Unmarshal(bodyBytes, &resp)
	require.NoError(t, err, "Ошибка парсинга JSON ответа")
	return resp
}

func DeleteAdvertisement(
	t *testing.T,
	token string,
	adID string,
	expectedStatus int,
) {
	rawResp := advertisement.HttpDeleteAdvertisement(t, token, adID)
	require.Equal(t, expectedStatus, rawResp.StatusCode)
}
