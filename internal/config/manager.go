package config

import (
	"log"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

type ConfigManager struct {
	config     *Config
	configFile string
	mu         sync.RWMutex
	lastMod    time.Time
}

func NewConfigManager(filename string) (*ConfigManager, error) {
	cm := &ConfigManager{
		configFile: filename,
	}

	if err := cm.reload(); err != nil {
		return nil, err
	}

	return cm, nil
}

func (cm *ConfigManager) reload() error {
	data, err := os.ReadFile(cm.configFile)
	if err != nil {
		return err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return err
	}

	// Get file modification time
	fileInfo, err := os.Stat(cm.configFile)
	if err != nil {
		return err
	}

	cm.mu.Lock()
	cm.config = &config
	cm.lastMod = fileInfo.ModTime()
	cm.mu.Unlock()
	log.Printf("Config loaded/reloaded at %s", time.Now())

	return nil
}

func (cm *ConfigManager) checkAndReload() error {
	fileInfo, err := os.Stat(cm.configFile)
	if err != nil {
		return err
	}

	cm.mu.RLock()
	lastMod := cm.lastMod
	cm.mu.RUnlock()

	if fileInfo.ModTime().After(lastMod) {
		log.Println("Config file changed, reloading...")
		return cm.reload()
	}
	return nil
}

func (cm *ConfigManager) StartWatcher() {
	ticker := time.NewTicker(10 * time.Second)
	go func() {
		for range ticker.C {
			if err := cm.checkAndReload(); err != nil {
				log.Printf("Error reloading config: %v", err)
			}
		}
	}()
}

func (cm *ConfigManager) GetConfig() *Config {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.config
}
