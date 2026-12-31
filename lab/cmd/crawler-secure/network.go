package main

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
)

// Faixas reservadas que IsGlobalUnicast e IsPrivate não barram.
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // operadoras (CGNAT)
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), // testes de desempenho
	netip.MustParsePrefix("240.0.0.0/4"),
	// Endereços IPv6 que podem embutir um IPv4 interno.
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2002::/16"),
}

// safeTransport confere o IP no momento da conexão, depois do DNS. Assim, um
// domínio público que aponta para um IP interno também é barrado.
func safeTransport(labAddr string) *http.Transport {
	dialer := &net.Dialer{
		Timeout: timeout,
		Control: func(_, address string, _ syscall.RawConn) error {
			if address == labAddr {
				return nil
			}
			return checkPublic(address)
		},
	}
	return &http.Transport{DialContext: dialer.DialContext}
}

func checkPublic(address string) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	ip := addrPort.Addr().Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || isReserved(ip) {
		return fmt.Errorf("IP não público: %s", ip)
	}
	return nil
}

func isReserved(ip netip.Addr) bool {
	for _, prefix := range reserved {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}
