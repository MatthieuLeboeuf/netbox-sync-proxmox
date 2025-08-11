package client

import (
	"crypto/tls"
	"net/http"
	"strconv"

	"github.com/MatthieuLeboeuf/netbox-sync-proxmox/config"
	"github.com/luthermonson/go-proxmox"
)

func GetProxmoxClient(source config.Source) *proxmox.Client {
	httpClient := http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: !source.ValidateCertificate,
			},
		},
	}

	httpScheme := "https"
	if source.DisableTLS {
		httpScheme = "http"
	}

	client := proxmox.NewClient(httpScheme+"://"+source.Host+":"+strconv.Itoa(source.Port)+"/api2/json",
		proxmox.WithHTTPClient(&httpClient),
		proxmox.WithAPIToken(source.TokenId, source.TokenSecret),
	)

	return client
}
