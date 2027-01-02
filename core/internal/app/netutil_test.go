package app

import "testing"

func TestIsVirtualAdapter(t *testing.T) {
	cases := map[string]bool{
		"vEthernet (WSL)":                    true,
		"vEthernet (WSL (Hyper-V firewall))": true,
		"vEthernet (Default Switch)":         true,
		"VMware Network Adapter VMnet8":      true,
		"VirtualBox Host-Only Network":       true,
		"docker0":                            true,
		"veth1a2b3c":                         true,
		"Ethernet":                           false,
		"Wi-Fi":                              false,
		"eth0":                               false,
		"wlan0":                              false,
		"en0":                                false,
	}
	for name, want := range cases {
		if got := isVirtualAdapter(name); got != want {
			t.Errorf("isVirtualAdapter(%q) = %v, want %v", name, got, want)
		}
	}
}
