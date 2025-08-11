package client

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"strconv"

	"github.com/MatthieuLeboeuf/netbox-sync-proxmox/config"
	"github.com/netbox-community/go-netbox/v4"
)

func GetNetboxClient(config config.Netbox) *netbox.APIClient {
	httpClient := http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: !config.ValidateCertificate,
			},
		},
	}

	httpScheme := "https"
	if config.DisableTLS {
		httpScheme = "http"
	}

	cfg := netbox.NewConfiguration()
	cfg.Servers[0].URL = httpScheme + "://" + config.Host + ":" + strconv.Itoa(config.Port)
	cfg.AddDefaultHeader("Authorization",
		fmt.Sprintf("Token %v", config.ApiToken),
	)
	cfg.AddDefaultHeader("Accept-Language", "en-US")
	cfg.HTTPClient = &httpClient

	return netbox.NewAPIClient(cfg)
}
