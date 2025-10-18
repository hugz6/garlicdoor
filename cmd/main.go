// Package main handles entrypoint
package main

import (
	"fmt"
	"garlicdoor/internal/appcfg"
	"garlicdoor/internal/config"
	"garlicdoor/internal/utils"
	"html/template"
	"log"
	"net/http"
	"time"
)

func main() {
	// Initialize appconfig
	appconf := appcfg.NewAppConfig()

	// Initialize config manager
	configManager, err := config.NewConfigManager("config.yaml")
	if err != nil {
		log.Fatal("Error loading config:", err)
	}

	// Start watching for config changes
	configManager.StartWatcher()
	log.Println("Config watcher started - changes will be auto-reloaded")

	// Parse template with custom functions
	tmpl := template.Must(template.New("index.html").Funcs(template.FuncMap{
		"markdownToHTML": utils.MarkdownToHTML,
	}).ParseFiles("templates/index.html"))

	// Handler for main page
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		// Get current config (thread-safe)
		cfg := configManager.GetConfig()

		tmplErr := tmpl.Execute(w, cfg)
		if tmplErr != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	// Serve static files (CSS, images)
	http.Handle("/static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("static"))))

	server := &http.Server{
		Addr:              fmt.Sprintf("%s:%s", appconf.Host, appconf.Port),
		ReadHeaderTimeout: time.Duration(appconf.ReadHeaderTimeout) * time.Second,
	}

	err = server.ListenAndServe()
	if err != nil {
		log.Fatal("Couldn't start http server: ", err)
	}

	log.Printf("Server started on http://%s:%s", appconf.Host, appconf.Port)
	log.Println("Configuration will auto-reload on changes")
}
