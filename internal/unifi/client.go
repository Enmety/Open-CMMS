package unifi

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	URL           string `json:"url"`
	APIKey        string `json:"api_key,omitempty"`
	HasAPIKey     bool   `json:"has_api_key"`
	InsecureTLS   bool   `json:"insecure_tls"`
	AutoWOOffline bool   `json:"auto_wo_offline"`
	Enabled       bool   `json:"enabled"`
}

type DiscoveredDevice struct {
	ExternalID  string `json:"external_id"`
	Suite       string `json:"suite"`       // network | protect | access
	Kind        string `json:"kind"`        // rack | gateway | switch | ap | camera | door_keypad_face | door_narrow_face
	AssetKind   string `json:"asset_kind"`  // maps to Open-CMMS asset kind
	Name        string `json:"name"`
	Model       string `json:"model"`
	IP          string `json:"ip"`
	MAC         string `json:"mac"`
	Serial      string `json:"serial"`
	Building    string `json:"building"`
	Room        string `json:"room"`
	Online      bool   `json:"online"`
	SnapshotURL string `json:"snapshot_url,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

type ScanResult struct {
	Source        string             `json:"source"` // "controller" | "demo"
	ControllerURL string             `json:"controller_url"`
	Devices       []DiscoveredDevice `json:"devices"`
	Warnings      []string           `json:"warnings,omitempty"`
}

// DemoCampusDevices returns a realistic demo campus inventory spanning UniFi
// Network, Protect, and Access (both keypad+face and narrow face-scan door
// readers) so admins can test 1-click import safely.
func DemoCampusDevices() []DiscoveredDevice {
	return []DiscoveredDevice{
		{
			ExternalID: "unifi-demo-rack-01", Suite: "network", Kind: "rack", AssetKind: "it",
			Name: "Server Room Rack A (42U)", Model: "UniFi Toolless Mini / 42U Core Rack",
			IP: "10.10.1.1", MAC: "74:AC:B9:10:00:01", Serial: "DEMO-RACK-42U-A",
			Building: "Main Campus", Room: "Server Room", Online: true,
			Notes: "Primary MDF broadcast & network rack (UPS + core switching).",
		},
		{
			ExternalID: "unifi-demo-gw-01", Suite: "network", Kind: "gateway", AssetKind: "it",
			Name: "UniFi Dream Machine Pro Max", Model: "UDM-Pro-Max",
			IP: "10.10.1.2", MAC: "74:AC:B9:10:00:02", Serial: "UDMPM-99102",
			Building: "Main Campus", Room: "Server Room", Online: true,
			Notes: "Campus UniFi OS gateway (Network + Protect + Access console).",
		},
		{
			ExternalID: "unifi-demo-sw-01", Suite: "network", Kind: "switch", AssetKind: "it",
			Name: "UniFi Pro Max 48 PoE Switch", Model: "USW-Pro-Max-48-PoE",
			IP: "10.10.1.10", MAC: "74:AC:B9:10:00:10", Serial: "USW48-44110",
			Building: "Main Campus", Room: "Server Room", Online: true,
			Notes: "Core PoE++ switch powering APs, Protect cameras, and Access hubs.",
		},
		{
			ExternalID: "unifi-demo-sw-02", Suite: "network", Kind: "switch", AssetKind: "it",
			Name: "UniFi Pro Aggregation Switch", Model: "USW-Pro-Aggregation",
			IP: "10.10.1.11", MAC: "74:AC:B9:10:00:11", Serial: "USWAG-44111",
			Building: "Main Campus", Room: "Server Room", Online: true,
			Notes: "10G/25G SFP+ fiber aggregation for Main Studio & NDI video VLAN.",
		},
		{
			ExternalID: "unifi-demo-ap-01", Suite: "network", Kind: "ap", AssetKind: "it",
			Name: "UniFi U7 Pro Max — Main Studio AP", Model: "U7-Pro-Max",
			IP: "10.10.2.21", MAC: "74:AC:B9:20:00:21", Serial: "U7PM-20021",
			Building: "Main Studio", Room: "Studio Floor", Online: true,
			Notes: "Ceiling-mounted Wi-Fi 7 AP serving production crew & wireless comms.",
		},
		{
			ExternalID: "unifi-demo-ap-02", Suite: "network", Kind: "ap", AssetKind: "it",
			Name: "UniFi U7 Pro — Lobby AP", Model: "U7-Pro",
			IP: "10.10.2.22", MAC: "74:AC:B9:20:00:22", Serial: "U7P-20022",
			Building: "Main Campus", Room: "Main Lobby", Online: true,
			Notes: "Guest & staff Wi-Fi 7 access point in Main Lobby.",
		},
		{
			ExternalID: "unifi-demo-cam-01", Suite: "protect", Kind: "camera", AssetKind: "it",
			Name: "Protect G5 Pro — Main Studio Front", Model: "UVC-G5-Pro",
			IP: "10.10.3.31", MAC: "74:AC:B9:30:00:31", Serial: "UVC5P-30031",
			Building: "Main Studio", Room: "Front Entrance", Online: true,
			SnapshotURL: "https://unifi.local/proxy/protect/api/cameras/unifi-demo-cam-01/snapshot",
			Notes: "4K PoE exterior camera covering Main Studio front approach.",
		},
		{
			ExternalID: "unifi-demo-cam-02", Suite: "protect", Kind: "camera", AssetKind: "it",
			Name: "Protect AI Pro — Server Room", Model: "UVC-AI-Pro",
			IP: "10.10.3.32", MAC: "74:AC:B9:30:00:32", Serial: "UVCAI-30032",
			Building: "Main Campus", Room: "Server Room", Online: true,
			SnapshotURL: "https://unifi.local/proxy/protect/api/cameras/unifi-demo-cam-02/snapshot",
			Notes: "Indoor rack-aisle security camera with motion alerts.",
		},
		{
			ExternalID: "unifi-demo-cam-03", Suite: "protect", Kind: "camera", AssetKind: "it",
			Name: "Protect G5 Bullet — Rear Loading Dock", Model: "UVC-G5-Bullet",
			IP: "10.10.3.33", MAC: "74:AC:B9:30:00:33", Serial: "UVC5B-30033",
			Building: "Main Studio", Room: "Rear Entrance", Online: true,
			SnapshotURL: "https://unifi.local/proxy/protect/api/cameras/unifi-demo-cam-03/snapshot",
			Notes: "Covers rear studio load-in bay and equipment dock.",
		},
		{
			ExternalID: "unifi-demo-door-01", Suite: "access", Kind: "door_keypad_face", AssetKind: "it",
			Name: "Main Studio Front Door (Keypad + Face Reader)", Model: "UA-G3-Pro (Keypad + Face)",
			IP: "10.10.4.41", MAC: "74:AC:B9:40:00:41", Serial: "UAG3P-40041",
			Building: "Main Studio", Room: "Front Entrance", Online: true,
			Notes: "UniFi Access keypad + facial recognition + NFC entry reader.",
		},
		{
			ExternalID: "unifi-demo-door-02", Suite: "access", Kind: "door_keypad_face", AssetKind: "it",
			Name: "Main Studio Rear Door (Keypad + Face Reader)", Model: "UA-G3-Pro (Keypad + Face)",
			IP: "10.10.4.42", MAC: "74:AC:B9:40:00:42", Serial: "UAG3P-40042",
			Building: "Main Studio", Room: "Rear Entrance", Online: true,
			Notes: "UniFi Access keypad + facial recognition reader at rear dock.",
		},
		{
			ExternalID: "unifi-demo-door-03", Suite: "access", Kind: "door_narrow_face", AssetKind: "it",
			Name: "Pastor Office Door (Narrow Face-Scan Reader)", Model: "UA-G3-Flex (Narrow Face-Scan)",
			IP: "10.10.4.43", MAC: "74:AC:B9:40:00:43", Serial: "UAG3F-40043",
			Building: "Main Campus", Room: "Pastor Office", Online: true,
			Notes: "Slim mullion-mount UniFi Access narrow face-scan door reader.",
		},
		{
			ExternalID: "unifi-demo-door-04", Suite: "access", Kind: "door_narrow_face", AssetKind: "it",
			Name: "Server Room Door (Narrow Face-Scan Reader)", Model: "UA-G3-Flex (Narrow Face-Scan)",
			IP: "10.10.4.44", MAC: "74:AC:B9:40:00:44", Serial: "UAG3F-40044",
			Building: "Main Campus", Room: "Server Room", Online: true,
			Notes: "Restricted MDF access narrow face-scan reader.",
		},
		{
			ExternalID: "unifi-demo-door-05", Suite: "access", Kind: "door_narrow_face", AssetKind: "it",
			Name: "Studio Floor Door (Narrow Face-Scan Reader)", Model: "UA-G3-Flex (Narrow Face-Scan)",
			IP: "10.10.4.45", MAC: "74:AC:B9:40:00:45", Serial: "UAG3F-40045",
			Building: "Main Studio", Room: "Studio Floor", Online: true,
			Notes: "Production floor access narrow face-scan reader.",
		},
	}
}

func newHTTPClient(insecureTLS bool) *http.Client {
	return &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureTLS}, //nolint:gosec // explicit opt-in for self-signed LAN UniFi OS controllers
		},
	}
}

func normalizeBaseURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ""
	}
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		u = "https://" + u
	}
	return strings.TrimRight(u, "/")
}

func doGetJSON(ctx context.Context, client *http.Client, url, apiKey string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if strings.TrimSpace(apiKey) != "" {
		req.Header.Set("X-API-KEY", strings.TrimSpace(apiKey))
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return fmt.Errorf("HTTP %d from %s: %s", resp.StatusCode, url, strings.TrimSpace(string(msg)))
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(dest)
}

// Discover queries a local UniFi OS controller across Network, Protect, and Access.
// Each suite fails gracefully so partial deployments (e.g. Network only) still import cleanly.
func Discover(ctx context.Context, cfg Config) ScanResult {
	baseURL := normalizeBaseURL(cfg.URL)
	res := ScanResult{
		Source:        "controller",
		ControllerURL: baseURL,
		Devices:       []DiscoveredDevice{},
	}
	if baseURL == "" {
		res.Warnings = append(res.Warnings, "UniFi controller URL is empty.")
		return res
	}
	client := newHTTPClient(cfg.InsecureTLS)

	// 1. UniFi Network (switches, gateways, APs)
	netDevs, netErr := discoverNetwork(ctx, client, baseURL, cfg.APIKey)
	if netErr != nil {
		res.Warnings = append(res.Warnings, "Network: "+netErr.Error())
	} else {
		res.Devices = append(res.Devices, netDevs...)
	}

	// 2. UniFi Protect (cameras + snapshot links)
	protDevs, protErr := discoverProtect(ctx, client, baseURL, cfg.APIKey)
	if protErr != nil {
		res.Warnings = append(res.Warnings, "Protect: "+protErr.Error())
	} else {
		res.Devices = append(res.Devices, protDevs...)
	}

	// 3. UniFi Access (door readers: keypad+face vs narrow face-scan)
	accDevs, accErr := discoverAccess(ctx, client, baseURL, cfg.APIKey)
	if accErr != nil {
		res.Warnings = append(res.Warnings, "Access: "+accErr.Error())
	} else {
		res.Devices = append(res.Devices, accDevs...)
	}

	return res
}

func discoverNetwork(ctx context.Context, client *http.Client, baseURL, apiKey string) ([]DiscoveredDevice, error) {
	// Try official integration v1 sites -> devices, fallback to classic stat/device
	var sitesResp struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := doGetJSON(ctx, client, baseURL+"/proxy/network/integration/v1/sites", apiKey, &sitesResp); err == nil && len(sitesResp.Data) > 0 {
		out := []DiscoveredDevice{}
		for _, site := range sitesResp.Data {
			var devResp struct {
				Data []struct {
					ID        string `json:"id"`
					Name      string `json:"name"`
					Model     string `json:"model"`
					MAC       string `json:"macAddress"`
					IP        string `json:"ipAddress"`
					State     string `json:"state"`
					Serial    string `json:"serial"`
					Shortname string `json:"shortname"`
				} `json:"data"`
			}
			if err := doGetJSON(ctx, client, fmt.Sprintf("%s/proxy/network/integration/v1/sites/%s/devices", baseURL, site.ID), apiKey, &devResp); err != nil {
				continue
			}
			for _, d := range devResp.Data {
				kind := classifyNetworkKind(d.Model + " " + d.Shortname + " " + d.Name)
				name := strings.TrimSpace(d.Name)
				if name == "" {
					name = d.Model
				}
				out = append(out, DiscoveredDevice{
					ExternalID: "unifi-net-" + firstNonEmpty(d.ID, d.MAC, name),
					Suite:      "network",
					Kind:       kind,
					AssetKind:  "it",
					Name:       name,
					Model:      d.Model,
					IP:         d.IP,
					MAC:        d.MAC,
					Serial:     d.Serial,
					Building:   firstNonEmpty(site.Name, "Main Campus"),
					Room:       "Network",
					Online:     strings.EqualFold(d.State, "ONLINE") || strings.EqualFold(d.State, "CONNECTED"),
					Notes:      fmt.Sprintf("UniFi Network %s (%s)", kind, d.Model),
				})
			}
		}
		return out, nil
	}

	var legacy struct {
		Data []struct {
			ID     string `json:"_id"`
			Name   string `json:"name"`
			Model  string `json:"model"`
			Type   string `json:"type"`
			MAC    string `json:"mac"`
			IP     string `json:"ip"`
			Serial string `json:"serial"`
			State  int    `json:"state"`
		} `json:"data"`
	}
	if err := doGetJSON(ctx, client, baseURL+"/proxy/network/api/s/default/stat/device", apiKey, &legacy); err != nil {
		return nil, err
	}
	out := make([]DiscoveredDevice, 0, len(legacy.Data))
	for _, d := range legacy.Data {
		kind := classifyNetworkKind(d.Type + " " + d.Model + " " + d.Name)
		name := firstNonEmpty(d.Name, d.Model, d.MAC)
		out = append(out, DiscoveredDevice{
			ExternalID: "unifi-net-" + firstNonEmpty(d.ID, d.MAC, name),
			Suite:      "network",
			Kind:       kind,
			AssetKind:  "it",
			Name:       name,
			Model:      d.Model,
			IP:         d.IP,
			MAC:        d.MAC,
			Serial:     d.Serial,
			Building:   "Main Campus",
			Room:       "Network",
			Online:     d.State == 1,
			Notes:      fmt.Sprintf("UniFi Network %s (%s)", kind, d.Model),
		})
	}
	return out, nil
}

func discoverProtect(ctx context.Context, client *http.Client, baseURL, apiKey string) ([]DiscoveredDevice, error) {
	var cams []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Model string `json:"type"`
		MAC   string `json:"mac"`
		Host  string `json:"host"`
		State string `json:"state"`
	}
	if err := doGetJSON(ctx, client, baseURL+"/proxy/protect/integration/v1/cameras", apiKey, &cams); err != nil {
		var boot struct {
			Cameras []struct {
				ID    string `json:"id"`
				Name  string `json:"name"`
				Model string `json:"type"`
				MAC   string `json:"mac"`
				Host  string `json:"host"`
				State string `json:"state"`
			} `json:"cameras"`
		}
		if err2 := doGetJSON(ctx, client, baseURL+"/proxy/protect/api/bootstrap", apiKey, &boot); err2 != nil {
			return nil, err
		}
		cams = boot.Cameras
	}
	out := make([]DiscoveredDevice, 0, len(cams))
	for _, c := range cams {
		snap := fmt.Sprintf("%s/proxy/protect/api/cameras/%s/snapshot", baseURL, c.ID)
		out = append(out, DiscoveredDevice{
			ExternalID:  "unifi-protect-" + firstNonEmpty(c.ID, c.MAC, c.Name),
			Suite:       "protect",
			Kind:        "camera",
			AssetKind:   "it",
			Name:        firstNonEmpty(c.Name, c.Model, "Protect Camera"),
			Model:       c.Model,
			IP:          c.Host,
			MAC:         c.MAC,
			Building:    "Main Campus",
			Room:        "Security & Cameras",
			Online:      strings.EqualFold(c.State, "CONNECTED") || strings.EqualFold(c.State, "ONLINE"),
			SnapshotURL: snap,
			Notes:       fmt.Sprintf("UniFi Protect Camera (%s) · Snapshot: %s", c.Model, snap),
		})
	}
	return out, nil
}

func discoverAccess(ctx context.Context, client *http.Client, baseURL, apiKey string) ([]DiscoveredDevice, error) {
	var resp struct {
		Data []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Alias    string `json:"alias"`
			Type     string `json:"type"`
			MAC      string `json:"mac"`
			IP       string `json:"ip"`
			IsOnline bool   `json:"is_online"`
			Status   string `json:"status"`
			Location string `json:"location_name"`
		} `json:"data"`
	}
	if err := doGetJSON(ctx, client, baseURL+"/proxy/access/api/v1/developer/devices", apiKey, &resp); err != nil {
		if err2 := doGetJSON(ctx, client, baseURL+"/proxy/access/api/v2/devices", apiKey, &resp); err2 != nil {
			return nil, err
		}
	}
	out := make([]DiscoveredDevice, 0, len(resp.Data))
	for _, d := range resp.Data {
		name := firstNonEmpty(d.Alias, d.Name, d.Type, "Access Reader")
		kind := classifyAccessKind(d.Type + " " + name)
		online := d.IsOnline || strings.EqualFold(d.Status, "online") || strings.EqualFold(d.Status, "connected")
		out = append(out, DiscoveredDevice{
			ExternalID: "unifi-access-" + firstNonEmpty(d.ID, d.MAC, name),
			Suite:      "access",
			Kind:       kind,
			AssetKind:  "it",
			Name:       name,
			Model:      d.Type,
			IP:         d.IP,
			MAC:        d.MAC,
			Building:   "Main Campus",
			Room:       firstNonEmpty(d.Location, "Access Doors"),
			Online:     online,
			Notes:      fmt.Sprintf("UniFi Access %s (%s)", kind, d.Type),
		})
	}
	return out, nil
}

func classifyNetworkKind(s string) string {
	l := strings.ToLower(s)
	switch {
	case strings.Contains(l, "udm") || strings.Contains(l, "uxg") || strings.Contains(l, "ugw") || strings.Contains(l, "gateway") || strings.Contains(l, "dream"):
		return "gateway"
	case strings.Contains(l, "usw") || strings.Contains(l, "switch") || strings.Contains(l, "agg"):
		return "switch"
	case strings.Contains(l, "uap") || strings.Contains(l, "u6") || strings.Contains(l, "u7") || strings.Contains(l, "ap"):
		return "ap"
	default:
		return "switch"
	}
}

func classifyAccessKind(s string) string {
	l := strings.ToLower(s)
	if strings.Contains(l, "pro") || strings.Contains(l, "intercom") || strings.Contains(l, "keypad") {
		return "door_keypad_face"
	}
	return "door_narrow_face"
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
