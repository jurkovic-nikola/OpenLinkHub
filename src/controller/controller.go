package controller

// Package: controller
// Author: Nikola Jurkovic
// License: GPL-3.0 or later

import (
	"OpenLinkHub/src/applications"
	"OpenLinkHub/src/appmonitor"
	"OpenLinkHub/src/audio"
	"OpenLinkHub/src/battery"
	"OpenLinkHub/src/config"
	"OpenLinkHub/src/dashboard"
	"OpenLinkHub/src/devices"
	"OpenLinkHub/src/devices/lcd"
	"OpenLinkHub/src/display"
	"OpenLinkHub/src/inputmanager"
	"OpenLinkHub/src/keyboards"
	"OpenLinkHub/src/language"
	"OpenLinkHub/src/logger"
	"OpenLinkHub/src/macro"
	"OpenLinkHub/src/media"
	"OpenLinkHub/src/metrics"
	"OpenLinkHub/src/monitor"
	"OpenLinkHub/src/motherboards"
	"OpenLinkHub/src/rgb"
	"OpenLinkHub/src/scheduler"
	"OpenLinkHub/src/server"
	"OpenLinkHub/src/stats"
	"OpenLinkHub/src/systeminfo"
	"OpenLinkHub/src/temperatures"
	"OpenLinkHub/src/uhwmon"
	"OpenLinkHub/src/version"
)

// Start will start new controller session
func Start() {
	version.Init()      // Build info
	config.Init()       // Configuration
	logger.Init()       // Logger
	display.Init()      // Displays
	media.Init()        // Media client
	audio.Init()        // Audio
	dashboard.Init()    // Dashboard
	systeminfo.Init()   // Build system info
	metrics.Init()      // Metrics
	rgb.Init()          // RGB
	lcd.Init()          // LCD
	temperatures.Init() // Temperatures
	keyboards.Init()    // Keyboards
	inputmanager.Init() // Input Manager
	applications.Init() // Applications
	appmonitor.Init()   // App Monitor
	stats.Init()        // Statistics
	macro.Init()        // Macro
	motherboards.Init() // Motherboards
	devices.Init()      // Devices
	battery.Init()      // Desktop battery
	monitor.Init()      // Monitor
	language.Init()     // Language
	scheduler.Init()    // Scheduler
	uhwmon.Init()       // HWMON integration
	server.Init()       // REST & WebUI
}

// Stop will stop device control
func Stop() {
	battery.Stop()      // Desktop battery
	uhwmon.Stop()       // HWMON integration
	appmonitor.Stop()   // App Monitor
	devices.Stop()      // Devices
	inputmanager.Stop() // Cleanup virtual devices
	audio.StopAudio()   // Virtual Audio
	media.Stop()        // Media client
}
