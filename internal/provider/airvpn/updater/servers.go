package updater

import (
	"context"
	"fmt"
	"net"
	"sort"

	"github.com/qdm12/gluetun/internal/constants/vpn"
	"github.com/qdm12/gluetun/internal/models"
	"github.com/qdm12/gluetun/internal/provider/common"
)

func (u *Updater) FetchServers(ctx context.Context, minServers int) (
	servers []models.Server, err error) {
	data, err := fetchAPI(ctx, u.client)
	if err != nil {
		return nil, fmt.Errorf("fetching API: %w", err)
	}

	const numberOfNetworkProtocols = 2
	expectedNumberOfServers := numberOfNetworkProtocols * len(data.Servers)
	if expectedNumberOfServers < minServers {
		return nil, fmt.Errorf("%w: %d and expected at least %d",
			common.ErrNotEnoughServers, expectedNumberOfServers, minServers)
	}

	for _, apiServer := range data.Servers {
		if apiServer.Health != "ok" {
			continue
		}

		apiIPs := []net.IP{
			apiServer.IPv4In1, apiServer.IPv4In2, apiServer.IPv4In3, apiServer.IPv4In4,
			apiServer.IPv6In1, apiServer.IPv6In2, apiServer.IPv6In3, apiServer.IPv6In4,
		}

		ips := make([]net.IP, 0, len(apiIPs))
		for _, apiIP := range apiIPs {
			if apiIP != nil {
				ips = append(ips, apiIP)
			}
		}
		sort.Slice(ips, func(i, j int) bool {
			return ips[i].String() < ips[j].String()
		})

		baseServer := models.Server{
			VPN:        vpn.OpenVPN,
			ServerName: apiServer.PublicName,
			Country:    apiServer.CountryName,
			City:       apiServer.Location,
			Region:     apiServer.Continent,
			IPs:        ips,
		}

		udpServer := baseServer
		udpServer.UDP = true
		servers = append(servers, udpServer)

		tcpServer := baseServer
		tcpServer.TCP = true
		servers = append(servers, tcpServer)
	}

	sort.Sort(models.SortableServers(servers))

	return servers, nil
}
