package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"
)

var startTime = time.Now().UTC()

var httpClient = &http.Client{
	Timeout: 2500 * time.Millisecond,
}

var regionNames = map[string]string{
	"ams": "Amsterdam, Netherlands",
	"arn": "Stockholm, Sweden",
	"cdg": "Paris, France",
	"dfw": "Dallas, Texas (US)",
	"ewr": "Secaucus, NJ (US)",
	"fra": "Frankfurt, Germany",
	"gru": "São Paulo, Brazil",
	"iad": "Ashburn, Virginia (US)",
	"jnb": "Johannesburg, South Africa",
	"lax": "Los Angeles, California (US)",
	"lhr": "London, United Kingdom",
	"nrt": "Tokyo, Japan",
	"ord": "Chicago, Illinois (US)",
	"sin": "Singapore",
	"sjc": "San Jose, California (US)",
	"syd": "Sydney, Australia",
	"yyz": "Toronto, Canada",
}

type ipWhoResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	City    string `json:"city"`
	Region  string `json:"region"`
	Country string `json:"country"`
	ASN     struct {
		ASN int    `json:"asn"`
		Org string `json:"org"`
		ISP string `json:"isp"`
	} `json:"connection"`
}

type NodeInfo struct {
	AppName        string
	ServerRegion   string
	ServerCity     string
	EdgeRegion     string
	EdgeCity       string
	MachineID      string
	MachineVersion string
	MemoryMB       string
	ClientIP       string
	ClientGeo      string
	ClientASN      string
	Protocol       string
	Via            string
	Hostname       string
	Arch           string
	Uptime         string
	Timestamp      string
	IsEdgeRouted   bool
}

const cardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>KJTDNET-FLYIO-CDN — {{.ServerRegion}}</title>
  <style>
    :root {
      --bg: #090d16;
      --card: rgba(17, 24, 39, 0.78);
      --border: rgba(148, 163, 184, 0.16);
      --accent: #8b5cf6;
      --accent-2: #06b6d4;
      --text: #f8fafc;
      --muted: #94a3b8;
      --badge-bg: rgba(139, 92, 246, 0.15);
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      min-height: 100vh;
      display: grid;
      place-items: center;
      padding: 1.5rem;
      background:
        radial-gradient(circle at 15% 15%, rgba(139, 92, 246, 0.18), transparent 40%),
        radial-gradient(circle at 85% 85%, rgba(6, 182, 212, 0.15), transparent 40%),
        var(--bg);
      color: var(--text);
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Inter, sans-serif;
    }
    .card {
      width: 100%;
      max-width: 640px;
      background: var(--card);
      backdrop-filter: blur(16px);
      border: 1px solid var(--border);
      border-radius: 20px;
      padding: 2rem;
      box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.6);
    }
    .header {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      gap: 1rem;
      padding-bottom: 1.5rem;
      border-bottom: 1px solid var(--border);
    }
    .eyebrow {
      font-size: 0.75rem;
      text-transform: uppercase;
      letter-spacing: 0.1em;
      color: var(--accent-2);
      font-weight: 600;
      margin-bottom: 0.35rem;
    }
    h1 {
      font-size: 1.65rem;
      font-weight: 700;
      letter-spacing: -0.02em;
    }
    .sub {
      color: var(--muted);
      font-size: 0.9rem;
      margin-top: 0.25rem;
    }
    .pill {
      display: inline-flex;
      align-items: center;
      gap: 0.45rem;
      padding: 0.4rem 0.85rem;
      border-radius: 999px;
      background: var(--badge-bg);
      border: 1px solid rgba(139, 92, 246, 0.35);
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 0.85rem;
      font-weight: 600;
      color: #c4b5fd;
      white-space: nowrap;
    }
    .dot {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: #22c55e;
      box-shadow: 0 0 8px #22c55e;
    }
    .route-banner {
      margin-top: 1.25rem;
      padding: 0.85rem 1rem;
      border-radius: 12px;
      background: rgba(15, 23, 42, 0.65);
      border: 1px solid var(--border);
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 0.875rem;
      gap: 0.75rem;
      flex-wrap: wrap;
    }
    .route-flow {
      display: flex;
      align-items: center;
      gap: 0.6rem;
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      flex-wrap: wrap;
    }
    .tag {
      padding: 0.2rem 0.5rem;
      border-radius: 6px;
      background: rgba(6, 182, 212, 0.15);
      color: #67e8f9;
      font-weight: 600;
    }
    .grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
      gap: 1rem;
      margin-top: 1.5rem;
    }
    .item {
      padding: 0.95rem 1.1rem;
      border-radius: 12px;
      background: rgba(15, 23, 42, 0.45);
      border: 1px solid var(--border);
    }
    .label {
      font-size: 0.72rem;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      color: var(--muted);
      margin-bottom: 0.35rem;
    }
    .value {
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 0.9rem;
      color: var(--text);
      word-break: break-word;
    }
    .footer {
      margin-top: 1.5rem;
      padding-top: 1rem;
      border-top: 1px solid var(--border);
      display: flex;
      justify-content: space-between;
      font-size: 0.78rem;
      color: var(--muted);
      flex-wrap: wrap;
      gap: 0.5rem;
    }
  </style>
</head>
<body>
  <main class="card">
    <div class="header">
      <div>
        <div class="eyebrow">KJTDNET-FLYIO-CDN</div>
        <h1>{{.ServerCity}}</h1>
        <div class="sub">App: <strong>{{.AppName}}</strong> · {{.MemoryMB}} MB VM ({{.Arch}})</div>
      </div>
      <div class="pill"><span class="dot"></span>{{.ServerRegion}}</div>
    </div>

    <div class="route-banner">
      <span style="color: var(--muted);">Request Path</span>
      <div class="route-flow">
        <span>Client ({{.ClientIP}})</span>
        <span>→</span>
        <span class="tag">Edge: {{.EdgeRegion}}</span>
        <span>→</span>
        <span class="tag">VM: {{.ServerRegion}}</span>
      </div>
    </div>

    <div class="grid">
      <div class="item">
        <div class="label">Serving Machine ID</div>
        <div class="value">{{.MachineID}}</div>
      </div>
      <div class="item">
        <div class="label">Ingress Edge Location</div>
        <div class="value">{{.EdgeCity}} ({{.EdgeRegion}})</div>
      </div>
      <div class="item">
        <div class="label">Client Geolocation</div>
        <div class="value">{{.ClientGeo}}</div>
      </div>
      <div class="item">
        <div class="label">Client ASN</div>
        <div class="value">{{.ClientASN}}</div>
      </div>
      <div class="item">
        <div class="label">Proxy Protocol / Via</div>
        <div class="value">{{.Protocol}} · {{.Via}}</div>
      </div>
      <div class="item">
        <div class="label">Machine Version / Uptime</div>
        <div class="value">{{.MachineVersion}} · {{.Uptime}}</div>
      </div>
    </div>

    <div class="footer">
      <span>Host: {{.Hostname}}</span>
      <span>{{.Timestamp}}</span>
    </div>
  </main>
</body>
</html>`

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func cityFor(code string) string {
	if name, ok := regionNames[strings.ToLower(code)]; ok {
		return name
	}
	return "Local / Unknown Region"
}

func extractClientIP(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("Fly-Client-IP"))
	if raw == "" {
		raw = strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
		if idx := strings.Index(raw, ","); idx != -1 {
			raw = strings.TrimSpace(raw[:idx])
		}
	}
	if raw == "" {
		host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
		if err == nil {
			raw = host
		} else {
			raw = strings.TrimSpace(r.RemoteAddr)
		}
	}
	return strings.Trim(raw, "[]")
}

func lookupGeoAndASN(ipStr string) (geo string, asn string) {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return "Unknown", "N/A"
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return "Local / Private Network", "N/A"
	}

	req, err := http.NewRequest(http.MethodGet, "https://ipwho.is/"+ip.String(), nil)
	if err != nil {
		return "Lookup Error", "N/A"
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return "Lookup Unavailable", "N/A"
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Sprintf("HTTP %d", resp.StatusCode), "N/A"
	}

	var payload ipWhoResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || !payload.Success {
		return "Unavailable", "N/A"
	}

	parts := []string{}
	if payload.City != "" {
		parts = append(parts, payload.City)
	}
	if payload.Region != "" {
		parts = append(parts, payload.Region)
	}
	if payload.Country != "" {
		parts = append(parts, payload.Country)
	}
	if len(parts) == 0 {
		geo = "Unknown"
	} else {
		geo = strings.Join(parts, ", ")
	}

	if payload.ASN.ASN > 0 {
		org := strings.TrimSpace(payload.ASN.Org)
		if org == "" {
			org = strings.TrimSpace(payload.ASN.ISP)
		}
		if org != "" {
			asn = fmt.Sprintf("AS%d (%s)", payload.ASN.ASN, org)
		} else {
			asn = fmt.Sprintf("AS%d", payload.ASN.ASN)
		}
	} else {
		asn = "N/A"
	}

	return geo, asn
}

func main() {
	tmpl := template.Must(template.New("card").Parse(cardHTML))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		serverReg := strings.ToLower(envOr("FLY_REGION", "local"))
		edgeReg := strings.ToLower(r.Header.Get("Fly-Region"))
		if edgeReg == "" {
			edgeReg = serverReg
		}

		clientIP := extractClientIP(r)
		clientGeo, clientASN := lookupGeoAndASN(clientIP)

		host, _ := os.Hostname()
		ver := envOr("FLY_MACHINE_VERSION", "dev")
		if len(ver) > 12 {
			ver = ver[:12]
		}

		data := NodeInfo{
			AppName:        envOr("FLY_APP_NAME", "kjtdnet-flyio-cdn"),
			ServerRegion:   strings.ToUpper(serverReg),
			ServerCity:     cityFor(serverReg),
			EdgeRegion:     strings.ToUpper(edgeReg),
			EdgeCity:       cityFor(edgeReg),
			MachineID:      envOr("FLY_MACHINE_ID", "local-dev"),
			MachineVersion: ver,
			MemoryMB:       envOr("FLY_VM_MEMORY_MB", "256"),
			ClientIP:       clientIP,
			ClientGeo:      clientGeo,
			ClientASN:      clientASN,
			Protocol:       strings.ToUpper(envOr("X-Forwarded-Proto", r.Header.Get("X-Forwarded-Proto"))),
			Via:            r.Header.Get("Via"),
			Hostname:       host,
			Arch:           runtime.GOARCH,
			Uptime:         time.Since(startTime).Truncate(time.Second).String(),
			Timestamp:      time.Now().UTC().Format(time.RFC3339),
			IsEdgeRouted:   edgeReg != serverReg,
		}
		if data.Protocol == "" {
			data.Protocol = "HTTP/1.1"
		}
		if data.Via == "" {
			data.Via = "direct"
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	port := envOr("PORT", "8080")
	log.Printf("Listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
