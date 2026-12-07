//go:build !windows

package probe

const resolvConf = "/etc/resolv.conf"

func discoverResolvers() ([]string, error) { return systemResolvers(resolvConf) }
