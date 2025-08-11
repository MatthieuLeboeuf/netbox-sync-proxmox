package main

import (
	"context"
	"fmt"
	"log"

	"github.com/MatthieuLeboeuf/netbox-sync-proxmox/client"
	"github.com/MatthieuLeboeuf/netbox-sync-proxmox/config"
)

func main() {
	cfg := config.Init()
	ctx := context.Background()

	nc := client.GetNetboxClient(cfg.Netbox)

	res, _, err := nc.VirtualizationAPI.
		VirtualizationClustersList(ctx).
		Execute()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(res)

	/*for _, source := range cfg.Sources {
		c := client.GetProxmoxClient(source)

		cluster, err := c.Cluster(ctx)
		if err != nil {
			panic(err)
		}
		fmt.Println(cluster.Name)
	}*/
}
