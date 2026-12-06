package cpro

// Package: Corsair Commander Pro
// Author: Nikola Jurkovic
// License: GPL-3.0 or later

import (
	"OpenLinkHub/src/cluster"
	"OpenLinkHub/src/common"
	"OpenLinkHub/src/config"
	"OpenLinkHub/src/dashboard"
	"OpenLinkHub/src/logger"
	"OpenLinkHub/src/metrics"
	"OpenLinkHub/src/openrgb"
	"OpenLinkHub/src/rgb"
	"OpenLinkHub/src/stats"
	"OpenLinkHub/src/temperatures"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sstallion/go-hid"
)

// ExternalLedDevice contains a list of supported external-LED devices connected to a HUB
type ExternalLedDevice struct {
	Index   int
	Name    string
	Total   int
	Command byte
	Amount  int
	Devices map[int]ExternalLedDevice
}

type ExternalHubData struct {
	PortId                  byte
	ExternalHubDeviceType   int
	ExternalHubDeviceAmount int
}

type DeviceProfile struct {
	Active             bool
	Path               string
	Product            string
	Serial             string
	Brightness         uint8
	BrightnessSlider   *uint8
	OriginalBrightness uint8
	RGBCluster         bool
	OpenRGBIntegration bool
	RGBProfiles        map[int]string
	SpeedProfiles      map[int]string
	ExternalHubs       map[int]*ExternalHubData
	Labels             map[int]string
	RgbOff             bool
}

type TemperatureProbe struct {
	ChannelId int
	Name      string
	Label     string
	Serial    string
	Product   string
}

type RailVoltage struct {
	Name  string
	Value float32
}

type Device struct {
	Debug                   bool
	dev                     *hid.Device
	Manufacturer            string                    `json:"manufacturer"`
	Product                 string                    `json:"product"`
	Serial                  string                    `json:"serial"`
	Path                    string                    `json:"path"`
	Firmware                string                    `json:"firmware"`
	Devices                 map[int]*Devices          `json:"devices"`
	UserProfiles            map[string]*DeviceProfile `json:"userProfiles"`
	DeviceProfile           *DeviceProfile
	ExternalLedDeviceAmount map[int]string
	ExternalLedDevice       []ExternalLedDevice
	TemperatureProbes       *[]TemperatureProbe
	RailVoltages            map[int]*RailVoltage
	activeRgb               map[int]*rgb.ActiveRGB
	Template                string
	Brightness              map[int]string
	HasLCD                  bool
	CpuTemp                 float32
	GpuTemp                 float32
	Rgb                     *rgb.RGB
	rgbMutex                sync.RWMutex
	Exit                    bool
	autoRefreshChan         chan struct{}
	speedRefreshChan        chan struct{}
	timer                   *time.Ticker
	timerSpeed              *time.Ticker
	mutex                   sync.Mutex
	deviceLock              sync.Mutex
	RGBModes                []string
	queue                   chan map[int][]byte
	instance                *common.Device
}

type Devices struct {
	ChannelId          int             `json:"channelId"`
	Type               byte            `json:"type"`
	Model              byte            `json:"-"`
	DeviceId           string          `json:"deviceId"`
	Name               string          `json:"name"`
	DefaultValue       byte            `json:"-"`
	Rpm                int16           `json:"rpm"`
	Temperature        float32         `json:"temperature"`
	TemperatureString  string          `json:"temperatureString"`
	LedChannels        uint8           `json:"-"`
	ContainsPump       bool            `json:"-"`
	Description        string          `json:"description"`
	HubId              string          `json:"-"`
	PumpModes          map[byte]string `json:"-"`
	Profile            string          `json:"profile"`
	RGB                string          `json:"rgb"`
	Label              string          `json:"label"`
	PortId             byte            `json:"-"`
	HasSpeed           bool
	HasTemps           bool
	IsTemperatureProbe bool
	ExternalLed        bool
}

var (
	pwd                        = ""
	cmdGetFirmware             = byte(0x02)
	cmdInitDevice              = byte(0x03)
	cmdGetConnectedFans        = byte(0x20)
	cmdGetConnectedProbes      = byte(0x10)
	cmdLedReset                = byte(0x37)
	cmdGetSpeed                = byte(0x21)
	cmdGetTemperature          = byte(0x11)
	cmdGetVolts                = byte(0x12)
	cmdSetSpeed                = byte(0x23)
	cmdFanMode                 = byte(0x28)
	cmdWriteLedConfig          = byte(0x35)
	cmdWriteColor              = byte(0x32)
	cmdRefresh                 = byte(0x33)
	cmdRefresh2                = byte(0x34)
	cmdPortState               = byte(0x38)
	fanModeAuto                = byte(0x00)
	deviceRefreshInterval      = 1500
	temperaturePullingInterval = 3000
	bufferSize                 = 64
	readBufferSite             = 16
	fanChannels                = 6
	temperatureChannels        = 4
	maxBufferSizePerRequest    = 50
	defaultSpeedValue          = 100
	maximumLedAmount           = 408
	i2cPrefix                  = "i2c"
	rgbProfileUpgrade          = []string{
		"arc",
		"gradient",
		"pastelrainbow",
		"pastelspiralrainbow",
		"rain",
	}
	rgbModes = []string{
		"arc",
		"circle",
		"circleshift",
		"colorpulse",
		"colorshift",
		"colorwarp",
		"cpu-temperature",
		"flickering",
		"gpu-temperature",
		"gradient",
		"off",
		"rain",
		"rainbow",
		"pastelrainbow",
		"rotator",
		"spinner",
		"static",
		"storm",
		"watercolor",
		"wave",
	}
	voltageRails = []string{"+12V", "+5V", "+3.3V"}
)

// Init will initialize a new device
func Init(vendorId, productId uint16, serial, path string) *common.Device {
	// Set global working directory
	pwd = config.GetConfig().ConfigPath

	// Open device, return if failure
	dev, err := hid.Open(vendorId, productId, serial)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "vendorId": vendorId, "productId": productId, "serial": serial}).Error("Unable to open HID device")
		return nil
	}

	// Init new struct with HID device
	d := &Device{
		dev:      dev,
		Template: "cpro.html",
		Path:     path,
		ExternalLedDeviceAmount: map[int]string{
			0: "No Device",
			1: "1 Device",
			2: "2 Devices",
			3: "3 Devices",
			4: "4 Devices",
			5: "5 Devices",
			6: "6 Devices",
			7: "7 Devices",
			8: "8 Devices",
			9: "9 Devices",
		},
		activeRgb: make(map[int]*rgb.ActiveRGB, 2),
		Brightness: map[int]string{
			0: "RGB Profile",
			1: "33 %",
			2: "66 %",
			3: "100 %",
		},
		RGBModes:         rgbModes,
		RailVoltages:     make(map[int]*RailVoltage, 3),
		autoRefreshChan:  make(chan struct{}),
		speedRefreshChan: make(chan struct{}),
		timer:            &time.Ticker{},
		timerSpeed:       &time.Ticker{},
	}

	// Bootstrap
	d.getManufacturer()        // Manufacturer
	d.getProduct()             // Product
	d.getSerial()              // Serial
	d.loadExternalDevices()    // External metadata
	d.loadRgb()                // Load RGB
	d.loadDeviceProfiles()     // Load all device profiles
	d.getDeviceFirmware()      // Firmware
	d.getDevices()             // Get devices connected to a hub
	d.setFanMode()             // Set default fan mode
	d.saveDeviceProfile()      // Create device profile
	d.getTemperatureProbe()    // Devices with temperature probes
	d.setColorEndpoint()       // Setup lightning
	d.setDefaults()            // Set default speed value
	d.setAutoRefresh()         // Set auto device refresh
	d.setDeviceColor(true)     // Device color
	d.setupOpenRGBController() // OpenRGB Controller
	d.setupClusterController() // RGB Cluster
	if config.GetConfig().Manual {
		fmt.Println(
			fmt.Sprintf("[%s [%s]] Manual flag enabled. Process will not monitor temperature or adjust fan speed.", d.Serial, d.Product),
		)
	} else {
		d.updateDeviceSpeed()
	}
	d.createDevice()     // Device register
	d.startQueueWorker() // Queue
	logger.Log(logger.Fields{"serial": d.Serial, "product": d.Product}).Info("Device successfully initialized")

	return d.instance
}

// createDevice will create new device register object
func (d *Device) createDevice() {
	d.instance = &common.Device{
		ProductType: common.ProductTypeCPro,
		Product:     d.Product,
		Serial:      d.Serial,
		Firmware:    d.Firmware,
		Image:       "icon-device.svg",
		Instance:    d,
		GetDevice:   d,
	}
}

// getDebugMode will set debug mode
func (d *Device) getDebugMode() {
	d.Debug = config.GetConfig().Debug
}

// ShutdownLed will reset LED ports and set device in 'hardware' mode
func (d *Device) ShutdownLed(portId byte, lightChannels int) {
	cfg := []byte{portId, 0x00, byte(lightChannels), 0x04, 0x00, 0x00, 0x00, 0x00, 0xff, 0xff, 0xff}
	_, err := d.transfer(cmdLedReset, []byte{portId})
	if err != nil {
		return
	}
	_, err = d.transfer(cmdRefresh2, []byte{portId})
	if err != nil {
		return
	}
	_, err = d.transfer(cmdPortState, []byte{portId, 0x01})
	if err != nil {
		return
	}
	_, err = d.transfer(cmdWriteLedConfig, cfg)
	if err != nil {
		return
	}
	_, err = d.transfer(cmdRefresh, []byte{0xff})
	if err != nil {
		return
	}
}

// GetRgbProfiles will return RGB profiles for a target device
func (d *Device) GetRgbProfiles() interface{} {
	tmp := *d.Rgb

	// Filter unsupported modes out
	profiles := make(map[string]rgb.Profile, len(tmp.Profiles))
	for key, value := range tmp.Profiles {
		if slices.Contains(rgbModes, key) {
			profiles[key] = value
		}
	}
	tmp.Profiles = profiles
	return tmp
}

// Stop will stop all device operations and switch a device back to hardware mode
func (d *Device) Stop() {
	d.Exit = true
	lightChannels := 0
	logger.Log(logger.Fields{"serial": d.Serial, "product": d.Product}).Info("Stopping device...")
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		externalHub := d.DeviceProfile.ExternalHubs[i]
		for _, device := range d.Devices {
			if device.PortId == externalHub.PortId {
				lightChannels += int(device.LedChannels)
			}
		}
		if lightChannels > 0 {
			if d.activeRgb[i] != nil {
				d.activeRgb[i].Exit <- true
				d.activeRgb[i] = nil
			}
			d.ShutdownLed(externalHub.PortId, lightChannels)
		}
	}

	d.timer.Stop()
	var once sync.Once
	go func() {
		once.Do(func() {
			if !config.GetConfig().Manual {
				d.timerSpeed.Stop()
				if d.speedRefreshChan != nil {
					close(d.speedRefreshChan)
				}
			}
			if d.autoRefreshChan != nil {
				close(d.autoRefreshChan)
			}
		})
	}()

	if d.dev != nil {
		err := d.dev.Close()
		if err != nil {
			logger.Log(logger.Fields{"error": err}).Error("Unable to close HID device")
		}
	}
	logger.Log(logger.Fields{"serial": d.Serial, "product": d.Product}).Info("Device stopped")
}

// StopDirty will device in a dirty way
func (d *Device) StopDirty() uint8 {
	d.Exit = true
	logger.Log(logger.Fields{"serial": d.Serial, "product": d.Product}).Info("Stopping device (dirty)...")
	d.timer.Stop()
	var once sync.Once
	go func() {
		once.Do(func() {
			if !config.GetConfig().Manual {
				d.timerSpeed.Stop()
				if d.speedRefreshChan != nil {
					close(d.speedRefreshChan)
				}
			}
			if d.autoRefreshChan != nil {
				close(d.autoRefreshChan)
			}
		})
	}()
	logger.Log(logger.Fields{"serial": d.Serial, "product": d.Product}).Info("Device stopped")
	return 1
}

// loadExternalDevices will load external device definitions
func (d *Device) loadExternalDevices() {
	externalDevicesFile := pwd + "/database/external/cpro.json"
	if common.FileExists(externalDevicesFile) {
		file, err := os.Open(externalDevicesFile)
		if err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": externalDevicesFile}).Warn("Unable to load external devices metadata")
			return
		}
		if err = json.NewDecoder(file).Decode(&d.ExternalLedDevice); err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": externalDevicesFile}).Warn("Unable to decode external devices metadata")
			return
		}
		err = file.Close()
		if err != nil {
			logger.Log(logger.Fields{"location": externalDevicesFile, "serial": d.Serial}).Warn("Failed to close external devices metadata")
		}
	} else {
		logger.Log(logger.Fields{"serial": d.Serial, "location": externalDevicesFile}).Warn("Unable to load external devices metadata")
		d.ExternalLedDevice = []ExternalLedDevice{
			{
				Index: 0,
				Name:  "No Device",
				Total: 0,
			},
			{
				Index: 1,
				Name:  "HD RGB Series Fan",
				Total: 12,
			},
			{
				Index: 2,
				Name:  "LL RGB Series Fan",
				Total: 16,
			},
			{
				Index: 3,
				Name:  "ML PRO RGB Series Fan",
				Total: 4,
			},
			{
				Index: 4,
				Name:  "QL RGB Series Fan",
				Total: 34,
			},
			{
				Index: 5,
				Name:  "8-LED Series Fan",
				Total: 8,
			},
			{
				Index: 6,
				Name:  "SP RGB Series Fan (1 LED)",
				Total: 1,
			},
			{
				Index: 7,
				Name:  "HD LED Strip",
				Total: 10,
			},
			{
				Index: 8,
				Name:  "LC100 Triangle",
				Total: 9,
			},
			{
				Index:  9,
				Name:   "LS Aurora 350 mm",
				Total:  40,
				Amount: 5,
			},
			{
				Index:  10,
				Name:   "LS Aurora 430 mm",
				Total:  49,
				Amount: 4,
			},
			{
				Index:  11,
				Name:   "LS100 250 mm",
				Total:  15,
				Amount: 9,
			},
			{
				Index:  12,
				Name:   "LS100 350 mm",
				Total:  21,
				Amount: 6,
			},
			{
				Index:  13,
				Name:   "LS100 450 mm",
				Total:  27,
				Amount: 5,
			},
			{
				Index:  14,
				Name:   "LS100 1.4 m",
				Total:  84,
				Amount: 1,
			},
		}
	}
}

// loadRgb will load RGB file if found, or create the default.
func (d *Device) loadRgb() {
	rgbDirectory := pwd + "/database/rgb/"
	rgbFilename := rgbDirectory + d.Serial + ".json"

	// Check if filename has .json extension
	if !common.IsValidExtension(rgbFilename, ".json") {
		return
	}

	if !common.FileExists(rgbFilename) {
		profile := rgb.GetRGB()
		profile.Device = d.Product

		if err := common.SaveJsonData(rgbFilename, profile); err != nil {
			logger.Log(logger.Fields{"error": err, "location": rgbFilename}).Error("Unable to write rgb profile data")
			return
		}
	}

	file, err := os.Open(rgbFilename)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": rgbFilename}).Warn("Unable to load RGB")
		return
	}
	if err = json.NewDecoder(file).Decode(&d.Rgb); err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": rgbFilename}).Warn("Unable to decode profile")
		return
	}
	err = file.Close()
	if err != nil {
		logger.Log(logger.Fields{"location": rgbFilename, "serial": d.Serial}).Warn("Failed to close file handle")
	}

	d.upgradeRgbProfile(rgbFilename, rgbProfileUpgrade)
}

// upgradeRgbProfile will upgrade current rgb profile list
func (d *Device) upgradeRgbProfile(path string, profiles []string) {
	save := false
	for _, profile := range profiles {
		pf := d.GetRgbProfile(profile)
		if pf == nil {
			save = true
			logger.Log(logger.Fields{"profile": profile}).Info("Upgrading RGB profile")
			template := rgb.GetRgbProfile(profile)
			if template == nil {
				d.Rgb.Profiles[profile] = rgb.Profile{}
			} else {
				d.Rgb.Profiles[profile] = *template
			}
		}
	}
	for key, val := range d.Rgb.Profiles {
		template := rgb.GetRgbProfile(key)
		if template == nil {
			continue
		}

		if val.Version != template.Version {
			d.Rgb.Profiles[key] = *template
			save = true
		}
	}
	if save {
		if err := common.SaveJsonData(path, d.Rgb); err != nil {
			logger.Log(logger.Fields{"error": err, "location": path}).Error("Unable to upgrade rgb profile data")
			return
		}
	}
}

// GetRgbProfile will return rgb.Profile struct
func (d *Device) GetRgbProfile(profile string) *rgb.Profile {
	if d.Rgb == nil {
		return nil
	}

	if val, ok := d.Rgb.Profiles[profile]; ok {
		return &val
	}
	return nil
}

// GetDeviceTemplate will return device template name
func (d *Device) GetDeviceTemplate() string {
	return d.Template
}

// loadDeviceProfiles will load custom user profiles
func (d *Device) loadDeviceProfiles() {
	profileList := make(map[string]*DeviceProfile)
	userProfileDirectory := pwd + "/database/profiles/"

	files, err := os.ReadDir(userProfileDirectory)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "location": userProfileDirectory, "serial": d.Serial}).Fatal("Unable to read content of a folder")
	}

	for _, fi := range files {
		pf := &DeviceProfile{}
		if fi.IsDir() {
			continue // Exclude folders if any
		}

		// Define a full path of filename
		profileLocation := userProfileDirectory + fi.Name()

		// Check if filename has .json extension
		if !common.IsValidExtension(profileLocation, ".json") {
			continue
		}

		fileName := strings.Split(fi.Name(), ".")[0]
		if !common.AlphanumericDashRegex.MatchString(fileName) {
			continue
		}

		fileSerial := ""
		if strings.Contains(fileName, "-") {
			fileSerial = strings.Split(fileName, "-")[0]
		} else {
			fileSerial = fileName
		}

		if fileSerial != d.Serial {
			continue
		}

		file, err := os.Open(profileLocation)
		if err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": profileLocation}).Warn("Unable to load profile")
			continue
		}
		if err = json.NewDecoder(file).Decode(pf); err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": profileLocation}).Warn("Unable to decode profile")
			continue
		}
		err = file.Close()
		if err != nil {
			logger.Log(logger.Fields{"location": profileLocation, "serial": d.Serial}).Warn("Failed to close file handle")
		}

		if pf.Serial == d.Serial {
			if fileName == d.Serial {
				profileList["default"] = pf
			} else {
				name := strings.Split(fileName, "-")[1]
				profileList[name] = pf
			}
			logger.Log(logger.Fields{"location": profileLocation, "serial": d.Serial}).Info("Loaded custom user profile")
		}
	}
	d.UserProfiles = profileList
	d.getDeviceProfile()
}

// getManufacturer will return device manufacturer
func (d *Device) getManufacturer() {
	manufacturer, err := d.dev.GetMfrStr()
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Fatal("Unable to get manufacturer")
	}
	d.Manufacturer = manufacturer
}

// getProduct will return device name
func (d *Device) getProduct() {
	product, err := d.dev.GetProductStr()
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Fatal("Unable to get product")
	}

	product = strings.ToUpper(product)
	d.Product = product
}

// getSerial will return device serial number
func (d *Device) getSerial() {
	serial, err := d.dev.GetSerialNbr()
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Fatal("Unable to get device serial number")
	}
	d.Serial = serial
}

// getDeviceFirmware will return a device firmware version out as string
func (d *Device) getDeviceFirmware() {
	_, err := d.transfer(cmdInitDevice, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to write to a device")
		return
	}

	fw, err := d.transfer(cmdGetFirmware, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to write to a device")
		return
	}

	v1, v2, v3 := int(fw[1]), int(fw[2]), int(fw[3])
	d.Firmware = fmt.Sprintf("%d.%d.%d", v1, v2, v3)
}

// getDeviceFirmware will return a device firmware version out as string
func (d *Device) setFanMode() {
	for device := range d.Devices {
		if d.Devices[device].HasSpeed {
			// fanModePwm := byte(0x02)
			_, err := d.transfer(cmdFanMode, []byte{0x02, byte(device), fanModeAuto})
			if err != nil {
				logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to set device mode")
				continue
			}
			/*
				_, err = d.transfer(byte(0x26), []byte{byte(device), 0x0f, 0xfa})
				if err != nil {
					logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to set device mode")
					continue
				}
			*/
		}
	}
}

// setDefaults will set default mode for all devices
func (d *Device) setDefaults() {
	channelDefaults := map[int]byte{}
	for device := range d.Devices {
		if d.Devices[device].HasSpeed {
			channelDefaults[device] = byte(defaultSpeedValue)
		}
	}
	d.setSpeed(channelDefaults)
}

// setSpeed will generate a speed buffer and send it to a device
func (d *Device) setSpeed(data map[int]byte) {
	d.deviceLock.Lock()
	defer d.deviceLock.Unlock()

	if d.Exit {
		return
	}
	for channel, value := range data {
		if d.Exit {
			return
		}
		_, err := d.transfer(cmdSetSpeed, []byte{byte(channel), value})
		if err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to set device speed")
			continue
		}
	}
}

// ResetSpeedProfiles will reset channel speed profile if it matches with the current speed profile
// This is used when speed profile is deleted from the UI
func (d *Device) ResetSpeedProfiles(profile string) {
	i := 0
	for _, device := range d.Devices {
		if device.HasSpeed {
			if device.Profile == profile {
				d.Devices[device.ChannelId].Profile = "Normal"
				i++
			}
		}
	}

	if i > 0 {
		// Save only if something was changed
		d.saveDeviceProfile()
	}
}

// getTemperatureProbe will return all devices with a temperature probe
func (d *Device) getTemperatureProbe() {
	var probes []TemperatureProbe

	keys := make([]int, 0)
	for k := range d.Devices {
		keys = append(keys, k)
	}

	for _, k := range keys {
		if d.Devices[k].IsTemperatureProbe {
			probe := TemperatureProbe{
				ChannelId: d.Devices[k].ChannelId,
				Name:      d.Devices[k].Name,
				Label:     d.Devices[k].Label,
				Serial:    d.Serial,
				Product:   d.Product,
			}
			probes = append(probes, probe)
		}
	}
	d.TemperatureProbes = &probes
}

// saveRgbProfile will save rgb profile data
func (d *Device) saveRgbProfile() {
	rgbDirectory := pwd + "/database/rgb/"
	rgbFilename := rgbDirectory + d.Serial + ".json"
	if common.FileExists(rgbFilename) {
		if err := common.SaveJsonData(rgbFilename, d.Rgb); err != nil {
			logger.Log(logger.Fields{"error": err, "location": rgbFilename}).Error("Unable to write rgb profile data")
			return
		}
	}
}

// ProcessNewGradientColor will create new gradient color
func (d *Device) ProcessNewGradientColor(profileName string) (uint8, uint) {
	if d.GetRgbProfile(profileName) == nil {
		logger.Log(logger.Fields{"serial": d.Serial, "profile": profileName}).Warn("Non-existing RGB profile")
		return 0, 0
	}

	pf := d.GetRgbProfile(profileName)
	if pf == nil {
		return 0, 0
	}

	if pf.Gradients == nil {
		return 0, 0
	}

	// find next available key
	nextID := 0
	for k := range pf.Gradients {
		if k >= nextID {
			nextID = k + 1
		}
	}
	pf.Gradients[nextID] = rgb.Color{Red: 0, Green: 255, Blue: 255}

	d.Rgb.Profiles[profileName] = *pf
	d.saveRgbProfile()
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(true)
	return 1, uint(nextID)
}

// ProcessDeleteGradientColor will delete gradient color
func (d *Device) ProcessDeleteGradientColor(profileName string) (uint8, uint) {
	if d.GetRgbProfile(profileName) == nil {
		logger.Log(logger.Fields{"serial": d.Serial, "profile": profileName}).Warn("Non-existing RGB profile")
		return 0, 0
	}

	pf := d.GetRgbProfile(profileName)
	if pf == nil {
		return 0, 0
	}

	if len(pf.Gradients) < 3 {
		return 2, 0
	}

	maxKey := -1
	for k := range pf.Gradients {
		if k > maxKey {
			maxKey = k
		}
	}
	delete(pf.Gradients, maxKey)

	d.Rgb.Profiles[profileName] = *pf
	d.saveRgbProfile()
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(true)
	return 1, uint(maxKey)
}

// UpdateRgbProfileData will update RGB profile data
func (d *Device) UpdateRgbProfileData(profileName string, profile rgb.Profile) uint8 {
	d.rgbMutex.Lock()
	defer d.rgbMutex.Unlock()

	if d.GetRgbProfile(profileName) == nil {
		logger.Log(logger.Fields{"serial": d.Serial, "profile": profile}).Warn("Non-existing RGB profile")
		return 0
	}

	pf := d.GetRgbProfile(profileName)
	if pf == nil {
		return 0
	}

	if profile.StartColor.Temperature < 0 || profile.StartColor.Temperature > 105 {
		return 0
	}

	if profile.MiddleColor.Temperature < 0 || profile.MiddleColor.Temperature > 105 {
		return 0
	}

	if profile.EndColor.Temperature < 0 || profile.EndColor.Temperature > 105 {
		return 0
	}

	profile.StartColor.Brightness = pf.StartColor.Brightness
	profile.EndColor.Brightness = pf.EndColor.Brightness
	profile.MiddleColor.Brightness = pf.MiddleColor.Brightness
	pf.StartColor = profile.StartColor
	pf.EndColor = profile.EndColor
	pf.MiddleColor = profile.MiddleColor
	pf.Speed = profile.Speed
	pf.Gradients = profile.Gradients

	d.Rgb.Profiles[profileName] = *pf
	d.saveRgbProfile()
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(true)
	return 1
}

// UpdateRgbProfile will update device RGB profile
func (d *Device) UpdateRgbProfile(channelId int, profile string) uint8 {
	if d.GetRgbProfile(profile) == nil {
		logger.Log(logger.Fields{"serial": d.Serial, "profile": profile}).Warn("Non-existing RGB profile")
		return 0
	}

	if d.DeviceProfile.OpenRGBIntegration {
		return 4
	}

	if d.DeviceProfile.RGBCluster {
		return 5
	}

	hasPump := false

	for _, device := range d.Devices {
		if device.ContainsPump {
			hasPump = true
			break
		}
	}

	if profile == "liquid-temperature" {
		if !hasPump {
			logger.Log(logger.Fields{"serial": d.Serial, "profile": profile}).Warn("Unable to apply liquid-temperature profile without a pump of AIO")
			return 2
		}
	}

	if channelId < 0 {
		for _, device := range d.Devices {
			if device.LedChannels > 0 {
				d.DeviceProfile.RGBProfiles[device.ChannelId] = profile
				d.Devices[device.ChannelId].RGB = profile
			}
		}
	} else {
		if _, ok := d.Devices[channelId]; ok {
			d.DeviceProfile.RGBProfiles[channelId] = profile // Set profile
			d.Devices[channelId].RGB = profile
		} else {
			return 0
		}
	}

	d.saveDeviceProfile() // Save profile
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(true)
	return 1
}

// setupClusterController will create Cluster Controller for RGB Cluster
func (d *Device) setupClusterController() {
	if d.DeviceProfile == nil {
		return
	}

	if !d.DeviceProfile.RGBCluster {
		return
	}

	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		externalHub := d.DeviceProfile.ExternalHubs[i]
		lightChannels := 0
		for _, device := range d.Devices {
			if device.PortId == externalHub.PortId && device.LedChannels > 0 {
				lightChannels += int(device.LedChannels)
			}
		}

		if lightChannels < 1 {
			continue
		}

		clusterController := &common.ClusterController{
			Product:      d.Product,
			Serial:       fmt.Sprintf("%s-%d", d.Serial, externalHub.PortId),
			LedChannels:  uint32(lightChannels),
			WriteColorEx: d.writeColorCluster,
			ChannelId:    int(externalHub.PortId),
		}

		cluster.Get().AddDeviceController(clusterController)
	}
}

// setupOpenRGBController will create RGBController object for OpenRGB Client Integration
func (d *Device) setupOpenRGBController() {
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		externalHub := d.DeviceProfile.ExternalHubs[i]
		serial := fmt.Sprintf("%s-%d", d.Serial, externalHub.PortId)

		lightChannels := 0
		for _, device := range d.Devices {
			if device.PortId == externalHub.PortId && device.LedChannels > 0 {
				lightChannels += int(device.LedChannels)
			}
		}

		if lightChannels < 1 {
			openrgb.RemoveDeviceControllerBySerial(serial)
			continue
		}

		portId := fmt.Sprintf("%s - LED Port %d", d.Product, externalHub.PortId+1)
		controller := &common.OpenRGBController{
			Name:         portId,
			Vendor:       "Corsair", // Static value
			Description:  "OpenLinkHub Backend Device",
			FwVersion:    d.Firmware,
			Serial:       serial,
			Location:     fmt.Sprintf("HID: %s-%d", d.Path, externalHub.PortId),
			Zones:        nil,
			Colors:       make([]byte, lightChannels*3),
			ActiveMode:   0,
			ChannelId:    int(externalHub.PortId),
			WriteColorEx: d.writeColorEx,
			DeviceType:   common.DeviceTypeCooler,
			ColorMode:    common.ColorModePerLed,
		}

		for _, device := range d.Devices {
			if device.PortId == externalHub.PortId && device.LedChannels > 0 {
				zone := common.OpenRGBZone{
					Name:     device.Name,
					NumLEDs:  uint32(device.LedChannels),
					ZoneType: common.ZoneTypeLinear,
				}
				controller.Zones = append(controller.Zones, zone)
			}
		}

		ctrl := openrgb.GetDeviceController(serial)
		if ctrl == nil {
			openrgb.AddDeviceController(controller)
		} else {
			openrgb.UpdateDeviceController(serial, controller)
		}
	}
}

// ProcessSetRgbCluster will update OpenRGB integration status
func (d *Device) ProcessSetRgbCluster(enabled bool) uint8 {
	if d.DeviceProfile == nil {
		return 0
	}
	if d.DeviceProfile.OpenRGBIntegration {
		return 2
	}

	lc := 0
	for _, device := range d.Devices {
		if device.LedChannels > 0 {
			lc += int(device.LedChannels)
		}
	}

	if lc == 0 {
		logger.Log(logger.Fields{"serial": d.Serial}).Warn("No compatible RGB devices found. RGB Cluster is unavailable")
		return 0
	}

	d.DeviceProfile.RGBCluster = enabled
	d.saveDeviceProfile() // Save profile
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(true)

	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		externalHub := d.DeviceProfile.ExternalHubs[i]
		serial := fmt.Sprintf("%s-%d", d.Serial, externalHub.PortId)

		if enabled {
			lightChannels := 0
			for _, device := range d.Devices {
				if device.PortId == externalHub.PortId && device.LedChannels > 0 {
					lightChannels += int(device.LedChannels)
				}
			}

			if lightChannels < 1 {
				continue
			}

			clusterController := &common.ClusterController{
				Product:      d.Product,
				Serial:       serial,
				LedChannels:  uint32(lightChannels),
				WriteColorEx: d.writeColorCluster,
				ChannelId:    int(externalHub.PortId),
			}

			cluster.Get().AddDeviceController(clusterController)
		} else {
			cluster.Get().RemoveDeviceControllerBySerial(serial)
		}
	}

	return 1
}

// UpdateDeviceSpeed will change device speed profile
func (d *Device) UpdateDeviceSpeed(channelId int, value uint16) uint8 {
	// Check if actual channelId exists in the device list
	if device, ok := d.Devices[channelId]; ok {
		if device.IsTemperatureProbe {
			return 0
		}
		channelSpeeds := map[int][]byte{}

		if value < 20 {
			value = 20
		}

		// Minimal pump speed should be 50%
		if device.ContainsPump {
			if value < 50 {
				value = 50
			}
		}
		channelSpeeds[device.ChannelId] = []byte{byte(value)}
		//d.setSpeed(channelSpeeds, 0)
		return 1
	}
	return 0
}

// GetTemperatureProbes will return a list of temperature probes
func (d *Device) GetTemperatureProbes() *[]TemperatureProbe {
	return d.TemperatureProbes
}

// UpdateDeviceLabel will set / update device label
func (d *Device) UpdateDeviceLabel(channelId int, label string) uint8 {
	if _, ok := d.Devices[channelId]; !ok {
		return 0
	}

	d.Devices[channelId].Label = label
	d.saveDeviceProfile()
	return 1
}

// SaveUserProfile will generate a new user profile configuration and save it to a file
func (d *Device) SaveUserProfile(profileName string) uint8 {
	if d.DeviceProfile != nil {
		profilePath := pwd + "/database/profiles/" + d.Serial + "-" + profileName + ".json"

		newProfile := d.DeviceProfile
		newProfile.Path = profilePath
		newProfile.Active = false

		buffer, err := json.Marshal(newProfile)
		if err != nil {
			logger.Log(logger.Fields{"error": err}).Error("Unable to convert to json format")
			return 0
		}

		// Create profile filename
		file, err := os.Create(profilePath)
		if err != nil {
			logger.Log(logger.Fields{"error": err, "location": newProfile.Path}).Error("Unable to create new device profile")
			return 0
		}

		_, err = file.Write(buffer)
		if err != nil {
			logger.Log(logger.Fields{"error": err, "location": newProfile.Path}).Error("Unable to write data")
			return 0
		}

		err = file.Close()
		if err != nil {
			logger.Log(logger.Fields{"error": err, "location": newProfile.Path}).Error("Unable to close file handle")
			return 0
		}
		d.loadDeviceProfiles()
		return 1
	}
	return 0
}

// ChangeDeviceBrightness will change device brightness
func (d *Device) ChangeDeviceBrightness(mode uint8) uint8 {
	d.DeviceProfile.Brightness = mode
	d.saveDeviceProfile()
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(true)
	return 1
}

// ChangeDeviceBrightnessValue will change device brightness via slider
func (d *Device) ChangeDeviceBrightnessValue(value uint8) uint8 {
	if value < 0 || value > 100 {
		return 0
	}

	d.DeviceProfile.BrightnessSlider = &value
	d.saveDeviceProfile()

	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(false)
	return 1
}

// SchedulerBrightness will change device brightness via scheduler
func (d *Device) SchedulerBrightness(value uint8) uint8 {
	if value == 0 {
		d.DeviceProfile.OriginalBrightness = *d.DeviceProfile.BrightnessSlider
		d.DeviceProfile.BrightnessSlider = &value
	} else {
		d.DeviceProfile.BrightnessSlider = &d.DeviceProfile.OriginalBrightness
	}

	d.saveDeviceProfile()
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(false)
	return 1
}

// ChangeDeviceProfile will change device profile
func (d *Device) ChangeDeviceProfile(profileName string) uint8 {
	if profile, ok := d.UserProfiles[profileName]; ok {
		currentProfile := d.DeviceProfile
		currentProfile.Active = false
		d.DeviceProfile = currentProfile
		d.saveDeviceProfile()

		// RGB reset
		for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
			if d.activeRgb[i] != nil {
				d.activeRgb[i].Exit <- true
				d.activeRgb[i] = nil
			}
		}

		for _, device := range d.Devices {
			if device.LedChannels > 0 {
				d.Devices[device.ChannelId].RGB = profile.RGBProfiles[device.ChannelId]
			}
			if device.HasSpeed {
				d.Devices[device.ChannelId].Profile = profile.SpeedProfiles[device.ChannelId]
			}
			d.Devices[device.ChannelId].Label = profile.Labels[device.ChannelId]
		}

		newProfile := profile
		newProfile.Active = true
		d.DeviceProfile = newProfile
		d.saveDeviceProfile()
		d.setDeviceColor(true)
		if !config.GetConfig().Manual {
			d.timerSpeed.Stop()
			d.updateDeviceSpeed()
		}
		return 1
	}
	return 0
}

// ProcessSetOpenRgbIntegration will update OpenRGB integration status
func (d *Device) ProcessSetOpenRgbIntegration(enabled bool) uint8 {
	if d.DeviceProfile == nil {
		return 0
	}

	if d.DeviceProfile.RGBCluster {
		return 2
	}

	d.DeviceProfile.OpenRGBIntegration = enabled
	d.saveDeviceProfile() // Save profile

	// RGB reset
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(true)

	if enabled {
		d.setupOpenRGBController()
	}
	return 1
}

// DeleteDeviceProfile deletes a device profile and its JSON file
func (d *Device) DeleteDeviceProfile(profileName string) uint8 {
	profile, ok := d.UserProfiles[profileName]
	if !ok {
		return 0
	}

	if !common.IsValidExtension(profile.Path, ".json") {
		return 0
	}

	if profile.Active {
		return 2
	}

	if err := os.Remove(profile.Path); err != nil {
		return 3
	}

	delete(d.UserProfiles, profileName)

	return 1
}

// UpdateSpeedProfile will update device channel speed.
func (d *Device) UpdateSpeedProfile(channelId int, profile string) uint8 {
	// Check if the profile exists
	profiles := temperatures.GetTemperatureProfile(profile)
	if profiles == nil {
		return 0
	}

	// If the profile is liquid temperature, check for the presence of AIOs
	if profiles.Sensor == temperatures.SensorTypeLiquidTemperature {
		// This device does not have an option for AIO pump
		return 2
	}

	// Block PSU profile type
	if profiles.Sensor == temperatures.SensorTypePSU {
		return 6
	}

	if profiles.Sensor == temperatures.SensorTypeTemperatureProbe {
		if strings.HasPrefix(profiles.Device, i2cPrefix) {
			if temperatures.GetMemoryTemperature(profiles.ChannelId) == 0 {
				return 5
			}
		} else {
			if profiles.Device != d.Serial {
				return 3
			}

			if _, ok := d.Devices[profiles.ChannelId]; !ok {
				return 4
			}
		}
	}

	// Check if actual channelId exists in the device list
	if _, ok := d.Devices[channelId]; ok {
		if d.Devices[channelId].HasSpeed {
			d.Devices[channelId].Profile = profile
		}
	}
	d.saveDeviceProfile()
	return 1
}

// UpdateDeviceMetrics will update device metrics
func (d *Device) UpdateDeviceMetrics() {
	for _, device := range d.Devices {
		header := &metrics.Header{
			Product:          d.Product,
			Serial:           d.Serial,
			Firmware:         d.Firmware,
			ChannelId:        strconv.Itoa(device.ChannelId),
			Name:             device.Name,
			Description:      device.Description,
			Profile:          device.Profile,
			Label:            device.Label,
			RGB:              device.RGB,
			AIO:              strconv.FormatBool(device.ContainsPump),
			ContainsPump:     strconv.FormatBool(device.ContainsPump),
			Temperature:      float64(device.Temperature),
			LedChannels:      strconv.Itoa(int(device.LedChannels)),
			Rpm:              device.Rpm,
			TemperatureProbe: strconv.FormatBool(device.IsTemperatureProbe),
		}
		metrics.Populate(header)
	}
}

// getDeviceProfile will load persistent device configuration
func (d *Device) getDeviceProfile() {
	if len(d.UserProfiles) == 0 {
		logger.Log(logger.Fields{"serial": d.Serial}).Warn("No profile found for device. Probably initial start")
	} else {
		for _, pf := range d.UserProfiles {
			if pf.Active {
				d.DeviceProfile = pf
			}
		}
	}
}

// saveDeviceProfile will save device profile for persistent configuration
func (d *Device) saveDeviceProfile() {
	d.deviceLock.Lock()
	defer d.deviceLock.Unlock()

	var defaultBrightness = uint8(100)
	profilePath := pwd + "/database/profiles/" + d.Serial + ".json"

	speedProfiles := make(map[int]string, len(d.Devices))
	rgbProfiles := make(map[int]string, len(d.Devices))
	labels := make(map[int]string, len(d.Devices))

	for _, device := range d.Devices {
		if device.LedChannels > 0 {
			rgbProfiles[device.ChannelId] = device.RGB
		}

		if device.HasSpeed {
			speedProfiles[device.ChannelId] = device.Profile
		}

		labels[device.ChannelId] = device.Label
	}

	deviceProfile := &DeviceProfile{
		Product:            d.Product,
		Serial:             d.Serial,
		RGBProfiles:        rgbProfiles,
		SpeedProfiles:      speedProfiles,
		ExternalHubs:       make(map[int]*ExternalHubData, 2),
		Labels:             labels,
		Path:               profilePath,
		BrightnessSlider:   &defaultBrightness,
		OriginalBrightness: 100,
	}

	if d.DeviceProfile == nil {
		for _, device := range d.Devices {
			if device.LedChannels > 0 {
				rgbProfiles[device.ChannelId] = "static"
			}
			labels[device.ChannelId] = "Set Label"
		}
		deviceProfile.Active = true

		for i := 0; i < 2; i++ {
			externalHubs := &ExternalHubData{
				PortId:                  byte(i),
				ExternalHubDeviceType:   0,
				ExternalHubDeviceAmount: 0,
			}
			deviceProfile.ExternalHubs[i] = externalHubs
		}
		d.DeviceProfile = deviceProfile
	} else {
		if d.DeviceProfile.BrightnessSlider == nil {
			deviceProfile.BrightnessSlider = &defaultBrightness
			d.DeviceProfile.BrightnessSlider = &defaultBrightness
		} else {
			deviceProfile.BrightnessSlider = d.DeviceProfile.BrightnessSlider
		}
		deviceProfile.ExternalHubs = d.DeviceProfile.ExternalHubs
		deviceProfile.OriginalBrightness = d.DeviceProfile.OriginalBrightness
		deviceProfile.Active = d.DeviceProfile.Active
		deviceProfile.Brightness = d.DeviceProfile.Brightness
		deviceProfile.RGBCluster = d.DeviceProfile.RGBCluster
		deviceProfile.OpenRGBIntegration = d.DeviceProfile.OpenRGBIntegration
		if len(d.DeviceProfile.Path) < 1 {
			deviceProfile.Path = profilePath
			d.DeviceProfile.Path = profilePath
		} else {
			deviceProfile.Path = d.DeviceProfile.Path
		}
		deviceProfile.RgbOff = d.DeviceProfile.RgbOff
	}

	// Fix profile paths if folder database/ folder is moved
	filename := filepath.Base(deviceProfile.Path)
	path := fmt.Sprintf("%s/database/profiles/%s", pwd, filename)
	if deviceProfile.Path != path {
		logger.Log(logger.Fields{"original": deviceProfile.Path, "new": path}).Warn("Detected mismatching device profile path. Fixing paths...")
		deviceProfile.Path = path
	}

	// Save profile
	if err := common.SaveJsonData(deviceProfile.Path, deviceProfile); err != nil {
		logger.Log(logger.Fields{"error": err, "location": deviceProfile.Path}).Error("Unable to write device profile data")
		return
	}

	d.loadDeviceProfiles()
}

// getDeviceData will fetch device data
func (d *Device) getDeviceData() {
	d.deviceLock.Lock()
	defer d.deviceLock.Unlock()

	if d.Exit {
		return
	}

	m := 0
	// Fans
	response, err := d.transfer(cmdGetConnectedFans, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to get connected devices")
		return
	}
	for s, i := 0, 1; s < fanChannels; s, i = s+1, i+1 {
		connected := response[i] > 0x00
		if connected {
			rpm, e := d.transfer(cmdGetSpeed, []byte{byte(s)})
			if e != nil {
				logger.Log(logger.Fields{"error": e, "channel": s, "serial": d.Serial}).Error("Unable to read get device speed")
				continue
			}
			val := binary.BigEndian.Uint16(rpm[1:])
			if _, ok := d.Devices[m]; ok {
				if val > 1 {
					d.Devices[m].Rpm = int16(val)
				}
			}
		}
		m++
	}

	// Temperature probes
	response, err = d.transfer(cmdGetConnectedProbes, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to get connected temperature probes")
		return
	}
	for z, k := 0, 1; z < temperatureChannels; z, k = z+1, k+1 {
		connected := response[k] == 0x01
		if connected {
			temp, e := d.transfer(cmdGetTemperature, []byte{byte(z)})
			if e != nil {
				logger.Log(logger.Fields{"error": e, "channel": z, "serial": d.Serial}).Error("Unable to read get device speed")
				continue
			}
			val := binary.BigEndian.Uint16(temp[1:]) / 100
			if _, ok := d.Devices[m]; ok {
				if val > 1 {
					d.Devices[m].Temperature = float32(val)
					d.Devices[m].TemperatureString = dashboard.GetDashboard().TemperatureToString(float32(val))
				}
			}
		}
		m++
	}

	// get the real power supply voltages
	for i, rail := range voltageRails {
		temp, e := d.transfer(cmdGetVolts, []byte{byte(i)})
		if e != nil {
			logger.Log(logger.Fields{
				"error":     e,
				"rail":      i,
				"rail_name": rail,
				"serial":    d.Serial,
			}).Error("Unable to read get volts")
			continue
		}

		railVoltage := float32(math.Round(float64(binary.BigEndian.Uint16(temp[1:]))/1000*100) / 100)

		d.RailVoltages[i] = &RailVoltage{Name: rail, Value: railVoltage}
	}

	// Update stats
	for key, value := range d.Devices {
		if value.Rpm > 0 || value.Temperature > 0 {
			rpmString := fmt.Sprintf("%v RPM", value.Rpm)
			temperatureString := dashboard.GetDashboard().TemperatureToString(value.Temperature)
			stats.UpdateDeviceStats(
				d.Serial,
				value.Name,
				temperatureString,
				rpmString,
				value.Label,
				key,
				value.Temperature,
				int(value.Rpm),
			)
		}
	}
}

// getDevices will fetch all devices connected to a hub
func (d *Device) getDevices() int {
	var devices = make(map[int]*Devices)
	m := 0

	// Fans
	response, err := d.transfer(cmdGetConnectedFans, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to get connected devices")
		return 0
	}
	for s, i := 0, 1; s < fanChannels; s, i = s+1, i+1 {
		connected := response[i] > 0x00
		if connected {
			rpm, e := d.transfer(cmdGetSpeed, []byte{byte(s)})
			if e != nil {
				logger.Log(logger.Fields{"error": e, "channel": s, "serial": d.Serial}).Error("Unable to read get device speed")
				continue
			}
			val := binary.BigEndian.Uint16(rpm[1:])
			if val > 0 {
				speedProfile := "Normal"
				label := "Set Label"
				if d.DeviceProfile != nil {
					// Profile is set
					if sp, ok := d.DeviceProfile.SpeedProfiles[m]; ok {
						// Profile device channel exists
						if temperatures.GetTemperatureProfile(sp) != nil { // Speed profile exists in configuration
							// Speed profile exists in configuration
							speedProfile = sp
						} else {
							logger.Log(logger.Fields{"serial": d.Serial, "profile": sp}).Warn("Tried to apply non-existing profile")
						}
					} else {
						logger.Log(logger.Fields{"serial": d.Serial, "profile": sp}).Warn("Tried to apply non-existing channel")
					}
					// Device label
					if lb, ok := d.DeviceProfile.Labels[m]; ok {
						if len(lb) > 0 {
							label = lb
						}
					}
				} else {
					logger.Log(logger.Fields{"serial": d.Serial}).Warn("DeviceProfile is not set, probably first startup")
				}

				// Build device object
				device := &Devices{
					ChannelId:   s,
					DeviceId:    fmt.Sprintf("%s-%v", "Fan", s),
					Name:        fmt.Sprintf("Fan %d", s+1),
					Rpm:         int16(val),
					Temperature: 0,
					Description: "Fan",
					LedChannels: 0,
					HubId:       d.Serial,
					Profile:     speedProfile,
					Label:       label,
					HasSpeed:    true,
					HasTemps:    false,
				}
				devices[m] = device
			}
		}
		m++
	}

	// Temperature probes
	response, err = d.transfer(cmdGetConnectedProbes, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to get connected temperature probes")
		return 0
	}
	for s, i := 0, 1; s < temperatureChannels; s, i = s+1, i+1 {
		connected := response[i] == 0x01
		if connected {
			temp, e := d.transfer(cmdGetTemperature, []byte{byte(s)})
			if e != nil {
				logger.Log(logger.Fields{"error": e, "channel": s, "serial": d.Serial}).Error("Unable to read get device speed")
				continue
			}
			val := binary.BigEndian.Uint16(temp[1:]) / 100

			label := "Set Label"
			if d.DeviceProfile != nil {
				// Device label
				if lb, ok := d.DeviceProfile.Labels[m]; ok {
					if len(lb) > 0 {
						label = lb
					}
				}
			}

			// Build device object
			device := &Devices{
				ChannelId:          m,
				DeviceId:           fmt.Sprintf("%s-%v", "Probe", s),
				Name:               fmt.Sprintf("Temperature Probe %d", s),
				Rpm:                0,
				Temperature:        float32(val),
				Description:        "Probe",
				LedChannels:        0,
				HubId:              d.Serial,
				HasSpeed:           false,
				HasTemps:           true,
				Label:              label,
				IsTemperatureProbe: true,
			}
			devices[m] = device
		}
		m++
	}

	// RGB
	if d.DeviceProfile != nil {
		for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
			externalHub := d.DeviceProfile.ExternalHubs[i]
			externalDeviceType := d.getExternalLedDevice(externalHub.ExternalHubDeviceType)
			if externalDeviceType != nil {
				LedChannels := uint8(externalDeviceType.Total)
				if externalDeviceType.Devices != nil && len(externalDeviceType.Devices) > 0 {
					for z := 0; z < len(externalDeviceType.Devices); z++ {
						kitDeviceName := externalDeviceType.Devices[z].Name
						ledAmount := externalDeviceType.Devices[z].Total

						rgbProfile := "static"
						label := "Set Label"

						if rp, ok := d.DeviceProfile.RGBProfiles[m]; ok {
							if d.GetRgbProfile(rp) != nil { // Speed profile exists in configuration
								// Speed profile exists in configuration
								rgbProfile = rp
							}
						}

						if lb, ok := d.DeviceProfile.Labels[m]; ok {
							label = lb
						}

						device := &Devices{
							ChannelId:   m,
							DeviceId:    fmt.Sprintf("%s-%v", "LED", m),
							Name:        kitDeviceName,
							Description: "LED",
							HubId:       d.Serial,
							LedChannels: uint8(ledAmount),
							RGB:         rgbProfile,
							PortId:      externalHub.PortId,
							HasSpeed:    false,
							HasTemps:    false,
							Label:       label,
						}
						devices[m] = device
						m++
					}
				} else {
					for z := 0; z < externalHub.ExternalHubDeviceAmount; z++ {
						rgbProfile := "static"
						label := "Set Label"

						if rp, ok := d.DeviceProfile.RGBProfiles[m]; ok {
							if d.GetRgbProfile(rp) != nil { // Speed profile exists in configuration
								// Speed profile exists in configuration
								rgbProfile = rp
							}
						}

						if lb, ok := d.DeviceProfile.Labels[m]; ok {
							label = lb
						}

						device := &Devices{
							ChannelId:   m,
							DeviceId:    fmt.Sprintf("%s-%v", "LED", m),
							Name:        externalDeviceType.Name,
							Description: "LED",
							HubId:       d.Serial,
							LedChannels: LedChannels,
							RGB:         rgbProfile,
							PortId:      externalHub.PortId,
							HasSpeed:    false,
							HasTemps:    false,
							Label:       label,
						}
						devices[m] = device
						m++
					}
				}
			}
		}
	}

	d.Devices = devices
	return len(devices)
}

// getExternalLedDevice will return ExternalLedDevice based on given device index
func (d *Device) getExternalLedDevice(index int) *ExternalLedDevice {
	for _, externalLedDevice := range d.ExternalLedDevice {
		if externalLedDevice.Index == index {
			return &externalLedDevice
		}
	}
	return nil
}

// setColorEndpoint will activate hub color endpoint for further usage
func (d *Device) setColorEndpoint() {
	for _, externalHub := range d.DeviceProfile.ExternalHubs {
		if externalHub.ExternalHubDeviceAmount > 0 {
			lightChannels := 0
			for _, device := range d.Devices {
				if device.PortId == externalHub.PortId {
					lightChannels += int(device.LedChannels)
				}
			}
			cfg := []byte{externalHub.PortId, 0x00, byte(lightChannels), 0x04, 0x00, 0x00, 0x00, 0x00, 0xff, 0xff, 0xff}
			_, err := d.transfer(cmdLedReset, []byte{externalHub.PortId})
			if err != nil {
				return
			}

			_, err = d.transfer(cmdWriteLedConfig, cfg)
			if err != nil {
				return
			}
		}
	}
}

// ResetRgb will reset the current rgb mode
func (d *Device) ResetRgb() {
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.getDevices()
	d.saveDeviceProfile()
	d.setDeviceColor(true)
}

// UpdateExternalHubDeviceType will update a device type connected to the external-LED hub
func (d *Device) UpdateExternalHubDeviceType(portId, externalType int) uint8 {
	if d.DeviceProfile != nil {
		if externalType == 0 {
			d.DeviceProfile.ExternalHubs[portId].ExternalHubDeviceType = externalType
			d.ResetRgb()
			return 1
		}
		if d.getExternalLedDevice(externalType) != nil {
			d.DeviceProfile.ExternalHubs[portId].ExternalHubDeviceType = externalType
			d.ResetRgb()
			return 1
		} else {
			return 2
		}
	}
	return 0
}

// UpdateExternalHubDeviceAmount will update device amount connected to an external-LED hub and trigger RGB reset
func (d *Device) UpdateExternalHubDeviceAmount(portId, externalDevices int) uint8 {
	if d.DeviceProfile != nil {
		if hub, ok := d.DeviceProfile.ExternalHubs[portId]; ok {
			for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
				if d.activeRgb[i] != nil {
					d.activeRgb[i].Exit <- true
					d.activeRgb[i] = nil
				}
			}
			d.resetColor()

			// Store current amount
			currentAmount := d.DeviceProfile.ExternalHubs[portId].ExternalHubDeviceAmount

			if deviceType := d.getExternalLedDevice(hub.ExternalHubDeviceType); deviceType != nil {
				if deviceType.Amount != 0 && externalDevices > deviceType.Amount {
					logger.Log(logger.Fields{"serial": d.Serial, "portId": portId}).Info("You have exceeded maximum amount of supported LED channels.")
					return 2
				}
			}

			// Init number of LED channels
			lightChannels := 0

			// Validate the maximum number of LED channels
			for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
				externalHub := d.DeviceProfile.ExternalHubs[i]
				if deviceType := d.getExternalLedDevice(externalHub.ExternalHubDeviceType); deviceType != nil {
					lightChannels += deviceType.Total * externalHub.ExternalHubDeviceAmount
				}
			}
			if lightChannels > maximumLedAmount {
				d.DeviceProfile.ExternalHubs[portId].ExternalHubDeviceAmount = currentAmount
				logger.Log(logger.Fields{"serial": d.Serial, "portId": portId}).Info("You have exceeded maximum amount of supported LED channels.")
				return 2
			}

			d.DeviceProfile.ExternalHubs[portId].ExternalHubDeviceAmount = externalDevices
			for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
				if d.activeRgb[i] != nil {
					d.activeRgb[i].Exit <- true
					d.activeRgb[i] = nil
				}
			}
			d.getDevices()
			d.saveDeviceProfile()
			d.setDeviceColor(true)
			return 1
		}
	}
	return 0
}

// resetColor will reset current color and set everything to 0
func (d *Device) resetColor() {
	// Reset
	reset := map[int][]byte{}
	var buffer []byte

	// Get the number of LED channels we have
	lightChannels := 0
	for _, device := range d.Devices {
		if device.LedChannels > 0 {
			lightChannels += int(device.LedChannels)
		}
	}

	// Do we have any RGB component in the system?
	if lightChannels == 0 {
		logger.Log(logger.Fields{}).Info("No RGB compatible devices found")
		return
	}

	// Reset all channels
	color := &rgb.Color{
		Red:        0,
		Green:      0,
		Blue:       0,
		Brightness: 0,
	}
	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		externalHub := d.DeviceProfile.ExternalHubs[i]
		lightChannels = 0
		for _, device := range d.Devices {
			if device.PortId == externalHub.PortId {
				lightChannels += int(device.LedChannels)
			}
		}
		for i := 0; i < lightChannels; i++ {
			reset[i] = []byte{
				byte(color.Red),
				byte(color.Green),
				byte(color.Blue),
			}
		}

		buffer = rgb.SetColor(reset)
		d.writeColor(buffer, lightChannels, externalHub.PortId)
	}
}

// ControlDeviceRgb will change device brightness via schedulerSchedulerBrightness
func (d *Device) ControlDeviceRgb(value bool) {
	if d.DeviceProfile == nil {
		return
	}

	d.DeviceProfile.RgbOff = value
	d.saveDeviceProfile()

	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		if d.activeRgb[i] != nil {
			d.activeRgb[i].Exit <- true
			d.activeRgb[i] = nil
		}
	}
	d.setDeviceColor(true)
}

// setDeviceColor will activate and set device RGB
func (d *Device) setDeviceColor(resetColor bool) {
	// Reset
	reset := map[int][]byte{}
	var buffer []byte

	// Get the number of LED channels we have
	lightChannels := 0
	for _, device := range d.Devices {
		if device.LedChannels > 0 {
			lightChannels += int(device.LedChannels)
		}
	}

	// Do we have any RGB component in the system?
	if lightChannels == 0 {
		logger.Log(logger.Fields{}).Info("No RGB compatible devices found")
		return
	}

	// RGB Cluster
	if d.DeviceProfile.RGBCluster {
		logger.Log(logger.Fields{}).Info("Exiting setDeviceColor() due to RGB Cluster")
		return
	}

	// Reset all channels
	color := &rgb.Color{
		Red:        0,
		Green:      0,
		Blue:       0,
		Brightness: 0,
	}

	if resetColor {
		for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
			externalHub := d.DeviceProfile.ExternalHubs[i]
			lightChannels = 0
			for _, device := range d.Devices {
				if device.PortId == externalHub.PortId {
					lightChannels += int(device.LedChannels)
				}
			}
			for i := 0; i < lightChannels; i++ {
				reset[i] = []byte{
					byte(color.Red),
					byte(color.Green),
					byte(color.Blue),
				}
			}

			buffer = rgb.SetColor(reset)
			d.writeColor(buffer, lightChannels, externalHub.PortId)
		}
	}

	// OpenRGB
	if d.DeviceProfile.OpenRGBIntegration {
		logger.Log(logger.Fields{}).Info("Exiting setDeviceColor() due to OpenRGB client")
		return
	}

	// RGB Control
	if d.DeviceProfile.RgbOff {
		logger.Log(logger.Fields{}).Info("Exiting setDeviceColor() due to RGB being set to Off")
		return
	}

	// Are all devices under static mode?
	// In static mode, we only need to send color once;
	// there is no need for continuous packet sending.
	ledEnabledDevices, ledEnabledStaticDevices := 0, 0
	for _, device := range d.Devices {
		if device.LedChannels > 0 {
			ledEnabledDevices++ // device has LED
			if device.RGB == "static" {
				ledEnabledStaticDevices++ // led profile is set to static
			}
		}
	}

	if ledEnabledDevices > 0 || ledEnabledStaticDevices > 0 {
		if ledEnabledDevices == ledEnabledStaticDevices {
			profile := d.GetRgbProfile("static")
			if profile == nil {
				return
			}
			/*
				if d.DeviceProfile.Brightness != 0 {
					profile.StartColor.Brightness = rgb.GetBrightnessValue(d.DeviceProfile.Brightness)
				}
			*/
			profile.StartColor.Brightness = rgb.GetBrightnessValueFloat(*d.DeviceProfile.BrightnessSlider)
			profileColor := rgb.ModifyBrightness(profile.StartColor)
			for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
				externalHub := d.DeviceProfile.ExternalHubs[i]
				lightChannels = 0
				for _, device := range d.Devices {
					if device.PortId == externalHub.PortId {
						lightChannels += int(device.LedChannels)
					}
				}

				for i := 0; i < lightChannels; i++ {
					reset[i] = []byte{
						byte(profileColor.Red),
						byte(profileColor.Green),
						byte(profileColor.Blue),
					}
				}

				buffer = rgb.SetColor(reset)
				d.writeColor(buffer, lightChannels, externalHub.PortId)
			}
			return
		}
	}

	for i := 0; i < len(d.DeviceProfile.ExternalHubs); i++ {
		externalHub := d.DeviceProfile.ExternalHubs[i]
		if externalHub.ExternalHubDeviceAmount < 1 {
			continue
		}

		go func(externalHub ExternalHubData, i int) {
			startTime := time.Now()
			d.activeRgb[i] = rgb.Exit()

			// Generate random colors
			d.activeRgb[i].RGBStartColor = rgb.GenerateRandomColor(1)
			d.activeRgb[i].RGBEndColor = rgb.GenerateRandomColor(1)

			lc := 0
			keys := make([]int, 0)
			rgbSettings := make(map[int]*rgb.ActiveRGB)

			for k := range d.Devices {
				if d.Devices[k].PortId == externalHub.PortId && d.Devices[k].LedChannels > 0 {
					rgbCustomColor := true
					lc += int(d.Devices[k].LedChannels)
					keys = append(keys, k)

					profile := d.GetRgbProfile(d.Devices[k].RGB)
					if profile == nil {
						continue
					}

					rgbModeSpeed := common.FClamp(profile.Speed, 0.1, 10)
					// Check if we have custom colors
					if (rgb.Color{}) == profile.StartColor || (rgb.Color{}) == profile.EndColor {
						rgbCustomColor = false
					}

					r := rgb.New(
						int(d.Devices[k].LedChannels),
						rgbModeSpeed,
						nil,
						nil,
						profile.Brightness,
						common.Clamp(profile.Smoothness, 1, 100),
						time.Duration(rgbModeSpeed)*time.Second,
						rgbCustomColor,
					)

					r.MinTemp = profile.MinTemp
					r.MaxTemp = profile.MaxTemp

					if rgbCustomColor {
						r.RGBStartColor = &profile.StartColor
						r.RGBEndColor = &profile.EndColor
						r.RGBMiddleColor = &profile.MiddleColor
					} else {
						r.RGBStartColor = d.activeRgb[i].RGBStartColor
						r.RGBEndColor = d.activeRgb[i].RGBEndColor
						r.RGBMiddleColor = d.activeRgb[i].RGBMiddleColor
					}

					if r.RGBMiddleColor == nil {
						r.RGBMiddleColor = &rgb.Color{}
					}

					r.RGBBrightness = rgb.GetBrightnessValueFloat(*d.DeviceProfile.BrightnessSlider)
					r.RGBStartColor.Brightness = r.RGBBrightness
					r.RGBEndColor.Brightness = r.RGBBrightness
					r.RGBMiddleColor.Brightness = r.RGBBrightness
					r.GradientList = profile.Gradients

					r.ChannelId = k
					rgbSettings[k] = r
				} else {
					continue
				}
			}
			sort.Ints(keys)

			for {
				buff := make([]byte, 0)
				select {
				case <-d.activeRgb[i].Exit:
					return
				default:
					for _, k := range keys {
						r := rgbSettings[k]
						switch d.Devices[k].RGB {
						case "off":
							{
								for n := 0; n < int(d.Devices[k].LedChannels); n++ {
									buff = append(buff, []byte{0, 0, 0}...)
								}
							}
						case "rainbow":
							{
								r.Rainbow(startTime)
								buff = append(buff, r.Output...)
							}
						case "pastelrainbow":
							{
								r.PastelRainbow(startTime)
								buff = append(buff, r.Output...)
							}
						case "arc":
							{
								r.Arc(startTime)
								buff = append(buff, r.Output...)
							}
						case "rain":
							{
								r.Rain(startTime)
								buff = append(buff, r.Output...)
							}
						case "watercolor":
							{
								r.Watercolor(startTime)
								buff = append(buff, r.Output...)
							}
						case "gradient":
							{
								r.ColorshiftGradient(startTime, r.GradientList, r.RgbModeSpeed)
								buff = append(buff, r.Output...)
							}
						case "cpu-temperature":
							{
								r.Temperature(float64(d.CpuTemp))
								buff = append(buff, r.Output...)
							}
						case "gpu-temperature":
							{
								r.Temperature(float64(d.GpuTemp))
								buff = append(buff, r.Output...)
							}
						case "colorpulse":
							{
								r.Colorpulse(&startTime)
								buff = append(buff, r.Output...)
							}
						case "static":
							{
								r.Static()
								buff = append(buff, r.Output...)
							}
						case "rotator":
							{
								r.Rotator(&startTime)
								buff = append(buff, r.Output...)
							}
						case "wave":
							{
								r.Wave(&startTime)
								buff = append(buff, r.Output...)
							}
						case "storm":
							{
								r.Storm()
								buff = append(buff, r.Output...)
							}
						case "flickering":
							{
								r.Flickering(&startTime)
								buff = append(buff, r.Output...)
							}
						case "colorshift":
							{
								r.Colorshift(&startTime, d.activeRgb[i])
								buff = append(buff, r.Output...)
							}
						case "circleshift":
							{
								r.CircleShift(&startTime)
								buff = append(buff, r.Output...)
							}
						case "circle":
							{
								r.Circle(&startTime)
								buff = append(buff, r.Output...)
							}
						case "spinner":
							{
								r.Spinner(&startTime)
								buff = append(buff, r.Output...)
							}
						case "colorwarp":
							{
								r.Colorwarp(&startTime, d.activeRgb[i])
								buff = append(buff, r.Output...)
							}
						}
					}
				}
				d.writeColor(buff, lc, externalHub.PortId)
				time.Sleep(10 * time.Millisecond)
			}
		}(*externalHub, i)
	}
}

// setCpuTemperature will store current CPU temperature
func (d *Device) setTemperatures() {
	d.CpuTemp = temperatures.GetCpuTemperature()
	d.GpuTemp = temperatures.GetGpuTemperature()
}

// setAutoRefresh will refresh device data
func (d *Device) setAutoRefresh() {
	d.timer = time.NewTicker(time.Duration(deviceRefreshInterval) * time.Millisecond)
	go func() {
		for {
			select {
			case <-d.timer.C:
				if d.Exit {
					return
				}
				d.setTemperatures()
				d.getDeviceData()
			case <-d.autoRefreshChan:
				d.timer.Stop()
				return
			}
		}
	}()
}

// updateDeviceSpeed will update device speed based on a temperature reading
func (d *Device) updateDeviceSpeed() {
	d.timerSpeed = time.NewTicker(time.Duration(temperaturePullingInterval) * time.Millisecond)
	go func() {
		tmp := make(map[int]string)
		for {
			select {
			case <-d.timerSpeed.C:
				var temp float32 = 0
				for _, device := range d.Devices {
					if device.HasSpeed {
						channelSpeeds := map[int]byte{}
						profiles := temperatures.GetTemperatureProfile(device.Profile)
						if profiles == nil {
							// No such profile, default to Normal
							profiles = temperatures.GetTemperatureProfile("Normal")
						}

						switch profiles.Sensor {
						case temperatures.SensorTypeGPU:
							{
								temp = temperatures.GetNVIDIAGpuTemperature(0)
								if temp == 0 {
									temp = temperatures.GetAMDGpuTemperature()
									if temp == 0 {
										if d.Debug {
											logger.Log(logger.Fields{"temperature": temp}).Warn("Unable to get sensor temperature. Going to fallback to CPU")
										}
										temp = temperatures.GetCpuTemperature()
									}
								}
							}
						case temperatures.SensorTypeCPU:
							{
								temp = temperatures.GetCpuTemperature()
								if temp == 0 {
									if d.Debug {
										logger.Log(logger.Fields{"temperature": temp, "serial": d.Serial}).Warn("Unable to get CPU sensor temperature.")
									}
								}
							}
						case temperatures.SensorTypeStorage:
							{
								temp = temperatures.GetStorageTemperature(profiles.Device)
								if temp == 0 {
									if d.Debug {
										logger.Log(logger.Fields{"temperature": temp, "serial": d.Serial, "hwmonDeviceId": profiles.Device}).Warn("Unable to get storage temperature.")
									}
								}
							}
						case temperatures.SensorTypeTemperatureProbe:
							{
								if strings.HasPrefix(profiles.Device, i2cPrefix) {
									temp = temperatures.GetMemoryTemperature(profiles.ChannelId)
								} else {
									if d.Devices[profiles.ChannelId].IsTemperatureProbe {
										temp = d.Devices[profiles.ChannelId].Temperature
									}
								}

								if temp == 0 {
									if d.Debug {
										logger.Log(logger.Fields{"temperature": temp, "serial": d.Serial, "channelId": profiles.ChannelId}).Warn("Unable to get probe temperature.")
									}
								}
							}
						case temperatures.SensorTypeCpuGpu:
							{
								cpuTemp := temperatures.GetCpuTemperature()
								gpuTemp := temperatures.GetNVIDIAGpuTemperature(0)
								if gpuTemp == 0 {
									gpuTemp = temperatures.GetAMDGpuTemperature()
								}

								if gpuTemp == 0 {
									if d.Debug {
										logger.Log(logger.Fields{"temperature": temp, "serial": d.Serial, "channelId": profiles.ChannelId, "cpu": cpuTemp, "gpu": gpuTemp}).Warn("Unable to get GPU temperature. Setting to 50")
									}
									gpuTemp = 50
								}

								temp = float32(math.Max(float64(cpuTemp), float64(gpuTemp)))
								if temp == 0 {
									if d.Debug {
										logger.Log(logger.Fields{"temperature": temp, "serial": d.Serial, "channelId": profiles.ChannelId, "cpu": cpuTemp, "gpu": gpuTemp}).Warn("Unable to get maximum temperature value out of 2 numbers.")
									}
								}
							}
						case temperatures.SensorTypeExternalHwMon:
							{
								temp = temperatures.GetHwMonTemperature(profiles.Device)
								if temp == 0 {
									if d.Debug {
										logger.Log(logger.Fields{"temperature": temp, "serial": d.Serial, "hwmonDeviceId": profiles.Device}).Warn("Unable to get hwmon temperature.")
									}
								}
							}
						case temperatures.SensorTypeExternalExecutable:
							{
								temp = temperatures.GetExternalBinaryTemperature(profiles.Device)
								if temp == 0 {
									if d.Debug {
										logger.Log(logger.Fields{"temperature": temp, "serial": d.Serial, "binary": profiles.Device}).Warn("Unable to get temperature from binary.")
									}
								}
							}
						case temperatures.SensorTypeMultiGPU:
							{
								temp = temperatures.GetGpuTemperatureIndex(int(profiles.GPUIndex))
								if temp == 0 {
									if d.Debug {
										logger.Log(logger.Fields{"temperature": temp, "serial": d.Serial, "hwmonDeviceId": profiles.Device}).Warn("Unable to get hwmon temperature.")
									}
								}
							}
						case temperatures.SensorTypeGlobalTemperature:
							{
								temp = stats.GetDeviceTemperature(profiles.Device, profiles.ChannelId)
								if temp == 0 {
									if d.Debug {
										logger.Log(logger.Fields{"temperature": temp, "serial": d.Serial, "hwmonDeviceId": profiles.Device}).Warn("Unable to get hwmon temperature.")
									}
								}
							}
						case temperatures.SensorTypeMultiGPUs:
							{
								maxGpuTemp := float32(0)

								for _, index := range config.GetConfig().NvidiaGpuIndex {
									gpuTemp := temperatures.GetNVIDIAGpuTemperature(index)
									if gpuTemp == 0 {
										if d.Debug {
											logger.Log(logger.Fields{
												"temperature": gpuTemp,
												"serial":      d.Serial,
												"channelId":   profiles.ChannelId,
												"gpuIndex":    index,
											}).Warn("Unable to get GPU temperature. Setting to 50")
										}
										gpuTemp = 50
									}

									if gpuTemp > maxGpuTemp {
										maxGpuTemp = gpuTemp
									}
								}
								temp = maxGpuTemp
							}
						}

						// All temps failed, default to 50
						if temp == 0 {
							temp = 50
						}

						if config.GetConfig().GraphProfiles {
							fansValue := temperatures.Interpolate(profiles.Points[1], temp)
							fans := int(math.Round(float64(fansValue)))

							// Failsafe
							if fans < 20 && !profiles.ZeroRpm {
								fans = 20
							}

							if fans > 100 {
								fans = 100
							}
							cp := fmt.Sprintf("%s-%d-%f", device.Profile, device.ChannelId, temp)
							if ok := tmp[device.ChannelId]; ok != cp {
								tmp[device.ChannelId] = cp
								channelSpeeds[device.ChannelId] = byte(fans)
								d.setSpeed(channelSpeeds)
							}
						} else {
							for i := 0; i < len(profiles.Profiles); i++ {
								profile := profiles.Profiles[i]
								minimum := profile.Min + 0.1
								if common.InBetween(temp, minimum, profile.Max) {
									cp := fmt.Sprintf("%s-%d-%d-%d-%d", device.Profile, device.ChannelId, profile.Id, profile.Fans, profile.Pump)
									if ok := tmp[device.ChannelId]; ok != cp {
										tmp[device.ChannelId] = cp

										if profile.Fans < 20 && !profiles.ZeroRpm {
											profile.Fans = 20
										}

										channelSpeeds[device.ChannelId] = byte(profile.Fans)
										d.setSpeed(channelSpeeds)
									}
								}
							}
						}
					}
				}
			case <-d.speedRefreshChan:
				d.timerSpeed.Stop()
				return
			}
		}
	}()
}

func (d *Device) writeColor(data []byte, lightChannels int, portId byte) {
	d.deviceLock.Lock()
	defer d.deviceLock.Unlock()

	if d.Exit {
		return
	}

	if _, err := d.transfer(cmdPortState, []byte{portId, 0x02}); err != nil {
		return
	}

	channels := [][]byte{
		make([]byte, lightChannels),
		make([]byte, lightChannels),
		make([]byte, lightChannels),
	}

	for i := 0; i < lightChannels; i++ {
		base := i * 3
		channels[0][i] = data[base]
		channels[1][i] = data[base+1]
		channels[2][i] = data[base+2]
	}

	channelChunks := make([][][]byte, 3)
	maxChunks := 0

	for c := 0; c < 3; c++ {
		channelChunks[c] = common.ProcessMultiChunkPacket(
			channels[c],
			maxBufferSizePerRequest,
		)
		if len(channelChunks[c]) > maxChunks {
			maxChunks = len(channelChunks[c])
		}
	}

	for i := 0; i < maxChunks; i++ {
		for c := 0; c < 3; c++ {
			if i >= len(channelChunks[c]) {
				continue
			}

			chunk := channelChunks[c][i]

			packet := make([]byte, len(chunk)+4)
			packet[0] = portId
			packet[1] = byte(i * maxBufferSizePerRequest)
			packet[2] = byte(len(chunk))
			packet[3] = byte(c)
			copy(packet[4:], chunk)

			if _, err := d.transfer(cmdWriteColor, packet); err != nil {
				logger.Log(logger.Fields{"error": err}).Errorf("Unable to write color channel %d", c)
				return
			}
		}
	}

	if _, err := d.transfer(cmdRefresh, []byte{0xff}); err != nil {
		return
	}
}

// writeColorEx will write data to the device from OpenRGB client
func (d *Device) writeColorEx(data []byte, index int) {
	if !d.DeviceProfile.OpenRGBIntegration {
		return
	}
	if d.Exit {
		return
	}

	// Copy data to avoid race conditions
	copyData := make([]byte, len(data))
	copy(copyData, data)

	// Create a map with the index as the key
	packetMap := map[int][]byte{
		index: copyData,
	}

	// Try to queue it without blocking
	select {
	case d.queue <- packetMap:
	default:
		// Queue full — drop packet silently (same as your original)
	}
}

// writeColorCluster will write data to the device from cluster client
func (d *Device) writeColorCluster(data []byte, index int) {
	if !d.DeviceProfile.RGBCluster {
		return
	}

	if d.Exit {
		return
	}

	lightChannels := len(data) / 3
	if lightChannels < 1 {
		return
	}

	d.writeColor(data, lightChannels, byte(index))
}

// clearQueue will clear queue
func (d *Device) clearQueue() {
	for {
		select {
		case <-d.queue:
		default:
			return
		}
	}
}

// startQueueWorker will initialize queue system and control packet flow towards the device
func (d *Device) startQueueWorker() {
	d.queue = make(chan map[int][]byte, 8)

	go func() {
		for packetMap := range d.queue {
			if d.Exit {
				return
			}

			keys := make([]int, 0, len(packetMap))
			for k := range packetMap {
				keys = append(keys, k)
			}
			sort.Ints(keys)

			for _, channelId := range keys {
				data := packetMap[channelId]
				lightChannels := len(data) / 3
				if lightChannels < 1 {
					return
				}
				d.writeColor(data, lightChannels, byte(channelId))
				_ = channelId
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
}

// transfer will send data to a device and retrieve device output
func (d *Device) transfer(endpoint byte, commands []byte) ([]byte, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	bufferW := make([]byte, bufferSize)
	bufferW[1] = endpoint
	index := 2
	if commands != nil {
		if len(commands) > bufferSize-1 {
			commands = commands[:bufferSize-1]
		}
		copy(bufferW[index:index+len(commands)], commands)
	}

	bufferR := make([]byte, readBufferSite)

	if _, err := d.dev.Write(bufferW); err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to write to a device")
		return bufferR, err
	}

	if _, err := d.dev.Read(bufferR); err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to read data from device")
		return bufferR, err
	}

	return bufferR, nil
}
