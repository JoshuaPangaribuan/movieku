package app

import (
	"net/http"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpclient"
)

type identityService struct {
	identitySettings
	client *http.Client
}

func openIdentityService(cfg config.Config) (identityService, error) {
	settings, err := loadIdentitySettings(cfg)
	if err != nil {
		return identityService{}, err
	}
	client, err := httpclient.New(httpclient.WithTimeout(settings.timeout))
	if err != nil {
		return identityService{}, err
	}
	return identityService{identitySettings: settings, client: client}, nil
}
