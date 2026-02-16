package path

import (
	"fmt"
)

const (
	AuthLoginPath        = "/auth/login"
	AdvertisementPath    = "/advertisement"
	AdvertisementsPath   = "/advertisements"
	MyAdvertisementsPath = "/my/advertisements"
)

func AdvertisementPhotosPath(id string) string {
	return fmt.Sprintf("/advertisements/%s/photos", id)
}
