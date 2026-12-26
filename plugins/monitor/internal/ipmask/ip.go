package ipmask

import (
	"net/netip"
	"strings"
)

func Audit(ip string) string   { return mask(ip, 48, "***") }
func Session(ip string) string { return mask(ip, 64, "") }

func mask(ip string, bits int, invalid string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return invalid
	}
	addr = addr.Unmap()
	if addr.Is4() {
		value := addr.String()
		return value[:strings.LastIndexByte(value, '.')+1] + "*"
	}
	return netip.PrefixFrom(addr, bits).Masked().String()
}
