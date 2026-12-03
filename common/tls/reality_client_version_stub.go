//go:build with_utls && !with_lx_reality_client_version

package tls

import E "github.com/sagernet/sing/common/exceptions"

func parseRealityClientVersion(string) ([3]byte, error) {
	return [3]byte{}, E.New("reality client_version requires with_lx_reality_client_version")
}
