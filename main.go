package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// Service represents a single item in our dashboard.
type Service struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

// ConfigFile is the name of the JSON file we will read/write.
const ConfigFile = "services.json"

// HTMLTemplate contains the full frontend (HTML, CSS, JS).
// Kept in a constant to ensure a single-binary distribution.
const HTMLTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>HomeLab Dashboard</title>
    <style>
        :root {
            --bg-color: #121212;
            --card-bg: #1e1e1e;
            --text-main: #e0e0e0;
            --text-sub: #a0a0a0;
            --accent: #bb86fc;
            --hover-bg: #2c2c2c;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
            background-color: var(--bg-color);
            color: var(--text-main);
            margin: 0;
            padding: 20px;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
        }
        header {
            display: flex;
            flex-wrap: wrap;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 1px solid #333;
        }
        h1 { margin: 0; font-size: 1.5rem; color: var(--accent); }
        
        /* Search Input */
        .search-box {
            background: var(--card-bg);
            border: 1px solid #333;
            color: var(--text-main);
            padding: 10px 15px;
            border-radius: 5px;
            width: 100%;
            max-width: 300px;
            font-size: 1rem;
            margin-top: 10px;
        }
        .search-box:focus {
            outline: none;
            border-color: var(--accent);
        }

        /* Grid Layout */
        .grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
            gap: 20px;
        }

        /* Service Card */
        .card {
            background-color: var(--card-bg);
            border-radius: 8px;
            padding: 20px;
            text-decoration: none;
            color: inherit;
            transition: transform 0.2s, background-color 0.2s;
            border: 1px solid #333;
            display: flex;
            flex-direction: column;
        }
        .card:hover {
            transform: translateY(-3px);
            background-color: var(--hover-bg);
            border-color: #444;
        }
        .card-header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 10px;
        }
        .service-name {
            font-weight: 700;
            font-size: 1.1rem;
        }
        .category-tag {
            font-size: 0.75rem;
            background-color: #333;
            padding: 2px 8px;
            border-radius: 12px;
            color: var(--accent);
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }
        .description {
            font-size: 0.9rem;
            color: var(--text-sub);
            line-height: 1.4;
        }
        .hidden { display: none !important; }
        
        @media (min-width: 600px) {
            .search-box { margin-top: 0; }
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>HomeLab Dashboard</h1>
            <input type="text" id="searchInput" class="search-box" placeholder="Search services...">
        </header>

        <div class="grid" id="serviceGrid">
            {{range .}}
            <a href="{{.URL}}" target="_blank" class="card" data-search="{{.Name}} {{.Description}} {{.Category}}">
                <div class="card-header">
                    <span class="service-name">{{.Name}}</span>
                    <span class="category-tag">{{.Category}}</span>
                </div>
                <div class="description">{{.Description}}</div>
            </a>
            {{else}}
            <p>No services found in configuration.</p>
            {{end}}
        </div>
    </div>

    <script>
        // Vanilla JS Search Filter
        document.getElementById('searchInput').addEventListener('keyup', function(e) {
            const term = e.target.value.toLowerCase();
            const cards = document.querySelectorAll('.card');

            cards.forEach(card => {
                const searchData = card.getAttribute('data-search').toLowerCase();
                if (searchData.includes(term)) {
                    card.classList.remove('hidden');
                } else {
                    card.classList.add('hidden');
                }
            });
        });
    </script>
</body>
</html>
`

// Global store for services to avoid reading disk on every request
var (
	services []Service
	mu       sync.RWMutex
)

func main() {
	// 1. Parse Command Line Flags
	port := flag.String("port", "8080", "Port to listen on")
	flag.Parse()

	// 2. Initialize Configuration
	if err := initConfig(); err != nil {
		log.Fatalf("Failed to initialize configuration: %v", err)
	}

	// 3. Setup Handler
	http.HandleFunc("/", dashboardHandler)

	// 4. Start Server
	addr := fmt.Sprintf("0.0.0.0:%s", *port)
	log.Printf("Starting HomeLab Dashboard on http://%s", addr)
	log.Printf("Edit %s to add your own services.", ConfigFile)
	
	server := &http.Server{
		Addr:         addr,
		Handler:      nil, // DefaultServeMux
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// initConfig checks for services.json, creates it if missing, and loads data.
func initConfig() error {
	// Check if file exists
	if _, err := os.Stat(ConfigFile); os.IsNotExist(err) {
		log.Println("Config file not found. Creating default services.json...")
		createDefaultConfig()
	}

	return loadServices()
}

// createDefaultConfig writes a sample JSON file to disk.
func createDefaultConfig() {
	defaults := []Service{
		{Name: "Router", URL: "http://192.168.1.1", Description: "Main network gateway admin panel", Category: "Network"},
		{Name: "Pi-hole", URL: "http://192.168.1.5/admin", Description: "Network-wide ad blocking", Category: "Network"},
		{Name: "Plex", URL: "http://192.168.1.10:32400", Description: "Media streaming server", Category: "Media"},
		{Name: "Grafana", URL: "http://192.168.1.20:3000", Description: "Metrics and monitoring dashboard", Category: "Monitoring"},
		{Name: "Portainer", URL: "http://192.168.1.20:9000", Description: "Docker container management", Category: "System"},
	}

	data, err := json.MarshalIndent(defaults, "", "  ")
	if err != nil {
		log.Printf("Error creating default config: %v", err)
		return
	}

	if err := os.WriteFile(ConfigFile, data, 0644); err != nil {
		log.Printf("Error writing default config file: %v", err)
	}
}

// loadServices reads the JSON file into memory.
func loadServices() error {
	mu.Lock()
	defer mu.Unlock()

	file, err := os.ReadFile(ConfigFile)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(file, &services); err != nil {
		return fmt.Errorf("invalid JSON syntax: %v", err)
	}
	
	log.Printf("Loaded %d services from config.", len(services))
	return nil
}

// dashboardHandler renders the template.
func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	// Optional: Reload config on refresh to catch changes without restart
	// In a high-traffic production app, you might cache this or use fsnotify.
	// For a homelab, reading on request is acceptable and convenient.
	_ = loadServices() 

	mu.RLock()
	defer mu.RUnlock()

	tmpl, err := template.New("index").Parse(HTMLTemplate)
	if err != nil {
		http.Error(w, "Internal Server Error: Template Parse", http.StatusInternalServerError)
		log.Printf("Template error: %v", err)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	if err := tmpl.Execute(w, services); err != nil {
		log.Printf("Template execution error: %v", err)
	}
}