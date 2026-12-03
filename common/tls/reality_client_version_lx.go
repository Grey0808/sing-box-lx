//go:build with_utls && with_lx_reality_client_version

package tls

import (
	"strconv"
	"strings"

	E "github.com/sagernet/sing/common/exceptions"
)

func parseRealityClientVersion(value string) ([3]byte, error) {
	var version [3]byte
	parts := strings.Split(value, ".")
	if len(parts) != len(version) {
		return version, E.New("invalid reality client_version: expected three decimal octets")
	}
	for index, part := range parts {
		octet, err := strconv.ParseUint(part, 10, 8)
		if err != nil || (len(part) > 1 && part[0] == '0') {
			return [3]byte{}, E.New("invalid reality client_version: expected three decimal octets")
		}
		version[index] = byte(octet)
	}
	return version, nil
}
