package client

// BootLinuxReq represents the payload for booting into a Linux installation environment.
type BootLinuxReq struct {
	Distro         string   `json:"distro"`
	Arch           string   `json:"arch"`
	Lang           string   `json:"lang"`
	Parameters     string   `json:"parameters"`
	AuthorizedKeys []string `json:"authorized_keys"`
}

// FirewallRule defines a single firewall rule.
type FirewallRule struct {
	Name   string `json:"name"`
	Proto  string `json:"proto"`
	Port   string `json:"port"`
	SrcIP  string `json:"src_ip"`
	DstIP  string `json:"dst_ip"`
	Action string `json:"action"`
}

// FirewallReq wraps firewall configuration for a server IP.
type FirewallReq struct {
	ServerIP     string         `json:"server_ip"`
	WhitelistHOS bool           `json:"whitelist_hos"`
	Rules        []FirewallRule `json:"rules"`
}

// resetRequest is the payload for reset calls.
type resetRequest struct {
	Type string `json:"type"`
}

// rescueRequest models enabling the rescue system.
type rescueRequest struct {
	OS             string   `json:"os"`
	AuthorizedKeys []string `json:"authorized_keys"`
}
