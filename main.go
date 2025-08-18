package main

import (
	"context"
	"log"

	"github.com/MatthieuLeboeuf/netbox-sync-proxmox/client"
	"github.com/MatthieuLeboeuf/netbox-sync-proxmox/config"
	"github.com/netbox-community/go-netbox/v4"
)

func main() {
	cfg := config.Init()
	ctx := context.Background()

	nc := client.GetNetboxClient(cfg.Netbox)

	log.Println("Loading data from netbox", cfg.Netbox.Host)

	// extract pve cluster object from netbox
	var pveCluster *netbox.ClusterType
	clusterTypes, _, err := nc.VirtualizationAPI.
		VirtualizationClusterTypesList(ctx).
		Execute()
	if err != nil {
		log.Fatal("Error fetching cluster types", err)
	}
	for _, result := range clusterTypes.Results {
		if result.Slug == "pve" {
			pveCluster = &result
		}
	}

	// if no object found, create on netbox
	if pveCluster == nil {
		pveCluster, _, err = nc.VirtualizationAPI.
			VirtualizationClusterTypesCreate(ctx).
			ClusterTypeRequest(netbox.ClusterTypeRequest{Name: "Proxmox VE", Slug: "pve"}).
			Execute()
		if err != nil {
			log.Fatal("Error creating cluster type", err)
		}
		log.Println("Created Proxmox VE cluster-type on netbox")
	}

	/*res, _, err := nc.VirtualizationAPI.
		VirtualizationClustersList(ctx).
		Execute()

	if err != nil {
		log.Fatal(err)
	}*/

	log.Println(pveCluster)

	/*for _, source := range cfg.Sources {
		c := client.GetProxmoxClient(source)

		cluster, err := c.Cluster(ctx)
		if err != nil {
			panic(err)
		}
		fmt.Println(cluster.Name)
	}*/
}
