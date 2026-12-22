package hs55W

// Package: CORSAIR HS55 WIRELESS
// Author: Nikola Jurkovic
// License: GPL-3.0 or later

import (
	"OpenLinkHub/src/audio"
	"OpenLinkHub/src/common"
	"OpenLinkHub/src/config"
	"OpenLinkHub/src/logger"
	"OpenLinkHub/src/rgb"
	"OpenLinkHub/src/stats"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"OpenLinkHub/src/inputmanager"
	"OpenLinkHub/src/macro"
	"github.com/sstallion/go-hid"
	"math/bits"
)

type Equalizer struct {
	Name  string
	Value float64
}

// DeviceProfile struct contains all device profile
type DeviceProfile struct {
	Active              bool
	Path                string
	Product             string
	Serial              string
	Brightness          uint8
	RGBProfile          string
	BrightnessSlider    *uint8
	OriginalBrightness  uint8
	Label               string
	Profile             int
	Equalizers          map[int]Equalizer
	SleepMode           int
	DisableMicIndicator int
	SideTone            int
	SideToneValue       int
	KeyAssignmentHash   string
	RgbOff              bool
}

type Device struct {
	Debug                 bool
	dev                   *common.Slipstream
	listener              *hid.Device
	Manufacturer          string `json:"manufacturer"`
	Product               string `json:"product"`
	Serial                string `json:"serial"`
	Firmware              string `json:"firmware"`
	activeRgb             *rgb.ActiveRGB
	UserProfiles          map[string]*DeviceProfile `json:"userProfiles"`
	ProfileOrder          []string                  `json:"profileOrder"`
	Devices               map[int]string            `json:"devices"`
	DeviceProfile         *DeviceProfile
	OriginalProfile       *DeviceProfile
	Template              string
	VendorId              uint16
	ProductId             uint16
	SlipstreamId          uint16
	Brightness            map[int]string
	LEDChannels           int
	ChangeableLedChannels int
	CpuTemp               float32
	GpuTemp               float32
	Layouts               []string
	Rgb                   *rgb.RGB
	Endpoint              byte
	SleepModes            map[int]string
	Connected             bool
	mutex                 sync.Mutex
	macroMutex            sync.Mutex
	Exit                  bool
	MuteStatus            byte
	MuteIndicators        map[int]string
	SideToneModes         map[int]string
	BatteryLevel          uint16
	RGBModes              []string
	ZoneAmount            int
	keyAssignmentFile     string
	KeyAssignment         map[int]inputmanager.KeyAssignment
	InputActions          map[uint16]inputmanager.InputAction
	KeyAssignmentTypes    map[int]string
	stopRepeat            chan struct{}
	stopRepeatMutex       sync.Mutex
	ModifierIndex         uint8
	MacroTracker          map[int]uint16
}

var (
	pwd                       = ""
	cmdSoftwareMode           = []byte{0x01, 0x03, 0x00, 0x02}
	cmdHardwareMode           = []byte{0x01, 0x03, 0x00, 0x01}
	cmdSleepMode              = []byte{0x01, 0x03, 0x00, 0x04}
	cmdGetFirmware            = []byte{0x02, 0x13}
	cmdOpenSleepWriteEndpoint = []byte{0x01, 0x0d, 0x00}
	cmdOpenWriteEndpoint      = []byte{0x0d, 0x01, 0x02}
	cmdSleep                  = []byte{0x01, 0x0e, 0x00}
	cmdBatteryLevel           = []byte{0x02, 0x0f}
	cmdBatteryCharge          = []byte{0x02, 0x10}
	cmdGetMicrophoneStatus    = []byte{0x02, 0xa6}
	cmdSidetoneMode           = []byte{0x01, 0x46, 0x00}
	cmdSidetone               = []byte{0x01, 0x47, 0x00}
	cmdEnable                 = []byte{0x01}
	cmdDisable                = []byte{0x00}
	bufferSize                = 64
	bufferSizeWrite           = bufferSize + 1
	headerSize                = 3
)

func Init(vendorId, slipstreamId, productId uint16, dev *common.Slipstream, endpoint byte, serial string) *Device {
	// Set global working directory
	pwd = config.GetConfig().ConfigPath

	// Init new struct with HID device
	d := &Device{
		dev:          dev,
		Template:     "hs55W.html",
		VendorId:     vendorId,
		ProductId:    productId,
		SlipstreamId: slipstreamId,
		Serial:       serial,
		Endpoint:     endpoint,
		Firmware:     "n/a",
		Brightness: map[int]string{
			0: "RGB Profile",
			1: "33 %",
			2: "66 %",
			3: "100 %",
		},
		Product: "HS55 WIRELESS",
		SleepModes: map[int]string{
			0:  "Off",
			1:  "1 minute",
			5:  "5 minutes",
			10: "10 minutes",
			15: "15 minutes",
			30: "30 minutes",
			60: "1 hour",
		},
		KeyAssignmentTypes: map[int]string{
			0:  "None",
			1:  "Media Keys",
			3:  "Keyboard",
			9:  "Mouse",
			10: "Macro",
			11: "Profile Switch",
		},
		InputActions:      inputmanager.GetInputActions(),
		keyAssignmentFile: "/database/key-assignments/hs55W.json",
		MacroTracker:      make(map[int]uint16),
		MuteIndicators: map[int]string{
			0: "Disabled",
			1: "Enabled",
		},
		SideToneModes: map[int]string{
			0: "Disabled",
			1: "Enabled",
		},
		ZoneAmount: 2,
	}

	d.getDebugMode()       // Debug mode
	d.loadDeviceProfiles() // Load all device profiles
	d.saveDeviceProfile()  // Save profile
	d.loadKeyAssignments() // Key Assignments
	return d
}

// updateStats will update device stats
func (d *Device) updateStats() {
	stats.UpdateDeviceConnectionStatus(d.Serial, d.Connected)
	batteryCharge, err := d.transfer(cmdBatteryCharge, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to get battery charge status")
		return
	}
	stats.UpdateBatteryChargeStatus(d.Serial, batteryCharge[4])
}

// configureHeadset will configure headset sidetone and active noise cancellation
func (d *Device) configureHeadset() {
	if d.DeviceProfile == nil {
		return
	}

	if d.DeviceProfile.SideTone == 1 {
		// Sidetone is enabled, ANC needs to be disabled
		buf := make([]byte, 1)
		buf[0] = 0x00

		// Setup Sidetone
		_, err := d.transfer(cmdSidetoneMode, buf)
		if err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to enable side tone")
			return
		}

		if d.DeviceProfile.SideToneValue < 0 {
			d.DeviceProfile.SideToneValue = 0
		}

		if d.DeviceProfile.SideToneValue > 100 {
			d.DeviceProfile.SideToneValue = 100
		}

		// Setup Sidetone value
		buf = make([]byte, 2)
		binary.LittleEndian.PutUint16(buf[0:2], uint16(d.DeviceProfile.SideToneValue*10)) // Sidetone 0-100 * 10
		_, err = d.transfer(cmdSidetone, buf)
		if err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to set side tone value")
			return
		}
	} else {
		// Disable sidetone
		buf := make([]byte, 1)
		buf[0] = 0x01
		_, err := d.transfer(cmdSidetoneMode, buf)
		if err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to enable side tone")
			return
		}
	}

	d.setupKeyAssignment()
}

// Stop will stop all device operations and switch a device back to hardware mode
func (d *Device) Stop() {
	// Placeholder
}

// StopInternal will stop all device operations and switch a device back to hardware mode
func (d *Device) StopInternal() {
	d.Exit = true
	logger.Log(logger.Fields{"serial": d.Serial, "product": d.Product}).Info("Stopping device...")
	if d.activeRgb != nil {
		d.activeRgb.Stop()
	}

	if d.Connected {
		d.setHardwareMode()
	}
	logger.Log(logger.Fields{"serial": d.Serial, "product": d.Product}).Info("Device stopped")
}

// StopDirty will stop devices in a dirty way
func (d *Device) StopDirty() uint8 {
	d.Exit = true
	logger.Log(logger.Fields{"serial": d.Serial, "product": d.Product}).Info("Stopping device (dirty)...")

	if d.activeRgb != nil {
		d.activeRgb.Stop()
	}

	logger.Log(logger.Fields{"serial": d.Serial, "product": d.Product}).Info("Device stopped")
	d.Connected = false
	return 1
}

// SetConnected will change connected status
func (d *Device) SetConnected(value bool) {
	if d.Connected {
		if d.activeRgb != nil {
			d.activeRgb.Exit <- true
			d.activeRgb = nil
		}
		d.Connected = value
		time.Sleep(1000 * time.Millisecond)
	}
}

// Connect will connect to a device
func (d *Device) Connect() {
	if !d.Connected {
		d.Connected = true
		d.getDeviceFirmware()   // Firmware
		d.getMicrophoneStatus() // Microphone status
		d.setSoftwareMode()     // Activate software mode
		d.getBatterLevel()      // Battery level
		d.configureHeadset()    // Headset config
		d.setEqualizer()        // Equalizer
		d.updateStats()         // Stats
	}
}

// GetDeviceTemplate will return device template name
func (d *Device) GetDeviceTemplate() string {
	return d.Template
}

// ChangeDeviceProfile will change device profile
func (d *Device) ChangeDeviceProfile(profileName string) uint8 {
	if profile, ok := d.UserProfiles[profileName]; ok {
		if !d.Connected {
			return 0
		}
		currentProfile := d.DeviceProfile
		currentProfile.Active = false
		d.DeviceProfile = currentProfile
		d.saveDeviceProfile()

		// RGB reset
		if d.activeRgb != nil {
			d.activeRgb.Exit <- true
			d.activeRgb = nil
		}

		newProfile := profile
		newProfile.Active = true
		d.DeviceProfile = newProfile
		d.saveDeviceProfile()
		d.configureHeadset()
		return 1
	}
	return 0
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

// rotateDeviceProfile will rotate and activate next user profile
func (d *Device) rotateDeviceProfile() {
	if d.DeviceProfile == nil || len(d.ProfileOrder) == 0 || len(d.UserProfiles) == 0 {
		return
	}

	var currentName string
	for name, profile := range d.UserProfiles {
		if profile.Active {
			currentName = name
			break
		}
	}

	if currentName == "" {
		next := d.ProfileOrder[0]
		d.ChangeDeviceProfile(next)
		return
	}
	idx := -1
	for i, name := range d.ProfileOrder {
		if name == currentName {
			idx = i
			break
		}
	}

	if idx == -1 {
		next := d.ProfileOrder[0]
		d.ChangeDeviceProfile(next)
		return
	}

	nextIdx := (idx + 1) % len(d.ProfileOrder)
	next := d.ProfileOrder[nextIdx]

	d.ChangeDeviceProfile(next)
	return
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

// getDebugMode will set debug mode
func (d *Device) getDebugMode() {
	d.Debug = config.GetConfig().Debug
}

// setHardwareMode will switch a device to hardware mode
func (d *Device) setHardwareMode() {
	_, err := d.transfer(cmdHardwareMode, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to change device mode")
	}
}

// getBatterLevel will return initial battery level
func (d *Device) getBatterLevel() {
	if d.Exit {
		return
	}
	batteryLevel, err := d.transfer(cmdBatteryLevel, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to get battery level")
	}
	d.BatteryLevel = binary.LittleEndian.Uint16(batteryLevel[4:6]) / 10
	stats.UpdateBatteryStats(d.Serial, d.Product, d.BatteryLevel, 2)
}

// setSoftwareMode will switch a device to software mode
func (d *Device) setSoftwareMode() {
	_, err := d.transfer(cmdSoftwareMode, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to change device mode")
	}
}

// SetSleepMode will switch a device to sleep mode
func (d *Device) SetSleepMode() {
	_, err := d.transfer(cmdSleepMode, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to change device mode")
	}
	//d.Connected = false
}

// GetSleepMode will return current sleep mode
func (d *Device) GetSleepMode() int {
	if d.DeviceProfile != nil {
		return d.DeviceProfile.SleepMode
	}
	return 0
}

// getDeviceFirmware will return a device firmware version out as string
func (d *Device) getDeviceFirmware() {
	fw, err := d.transfer(
		cmdGetFirmware,
		nil,
	)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to write to a device")
	}

	v1, v2, v3 := int(fw[4]), int(fw[5]), int(fw[6])
	d.Firmware = fmt.Sprintf("%d.%d.%d", v1, v2, v3)
}

// getMicrophoneStatus will return device microphone status
func (d *Device) getMicrophoneStatus() {
	status, err := d.transfer(
		cmdGetMicrophoneStatus,
		nil,
	)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to write to a device")
	}

	d.MuteStatus = status[4]           // 0 - Not muted, 1 - Muted
	shouldMute := d.MuteStatus == 0x01 // true if device reports muted

	// PulseAudio
	mute, err := common.GetPulseAudioMuteStatus()
	if err == nil {
		if mute != shouldMute {
			_, _ = common.MuteWithPulseAudioEx()
		}
	} else {
		// Fallback to ALSA
		mute, err = common.GetAlsaMuteStatus()
		if err == nil && mute != shouldMute {
			_, _ = common.MuteWithALSAEx()
		}
	}
}

// saveDeviceProfile will save device profile for persistent configuration
func (d *Device) saveDeviceProfile() {
	profilePath := pwd + "/database/profiles/" + d.Serial + ".json"

	deviceProfile := &DeviceProfile{
		Product: d.Product,
		Serial:  d.Serial,
		Path:    profilePath,
	}

	if d.DeviceProfile == nil {
		deviceProfile.RGBProfile = "headset"
		deviceProfile.Label = "Headset"
		deviceProfile.Active = true
		deviceProfile.SleepMode = 15
		deviceProfile.DisableMicIndicator = 0
		deviceProfile.Equalizers = map[int]Equalizer{
			1:  {Name: "32", Value: 0},
			2:  {Name: "64", Value: 0},
			3:  {Name: "125", Value: 0},
			4:  {Name: "250", Value: 0},
			5:  {Name: "500", Value: 0},
			6:  {Name: "1K", Value: 0},
			7:  {Name: "2K", Value: 0},
			8:  {Name: "4K", Value: 0},
			9:  {Name: "8K", Value: 0},
			10: {Name: "16K", Value: 0},
		}
		deviceProfile.SideToneValue = 100
	} else {
		if d.DeviceProfile.Equalizers == nil {
			deviceProfile.Equalizers = map[int]Equalizer{
				1:  {Name: "32", Value: 0},
				2:  {Name: "64", Value: 0},
				3:  {Name: "125", Value: 0},
				4:  {Name: "250", Value: 0},
				5:  {Name: "500", Value: 0},
				6:  {Name: "1K", Value: 0},
				7:  {Name: "2K", Value: 0},
				8:  {Name: "4K", Value: 0},
				9:  {Name: "8K", Value: 0},
				10: {Name: "16K", Value: 0},
			}
		} else {
			deviceProfile.Equalizers = d.DeviceProfile.Equalizers
		}

		if d.DeviceProfile.SleepMode == 0 {
			deviceProfile.SleepMode = 15
		} else {
			deviceProfile.SleepMode = d.DeviceProfile.SleepMode
		}

		deviceProfile.Active = d.DeviceProfile.Active
		deviceProfile.Label = d.DeviceProfile.Label
		deviceProfile.DisableMicIndicator = d.DeviceProfile.DisableMicIndicator
		deviceProfile.SideTone = d.DeviceProfile.SideTone
		deviceProfile.SideToneValue = d.DeviceProfile.SideToneValue
		deviceProfile.KeyAssignmentHash = d.DeviceProfile.KeyAssignmentHash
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

// UpdateDeviceKeyAssignment will update device key assignments
func (d *Device) UpdateDeviceKeyAssignment(keyIndex int, keyAssignment inputmanager.KeyAssignment) uint8 {
	if val, ok := d.KeyAssignment[keyIndex]; ok {
		if !d.Connected {
			return 0
		}
		val.Default = keyAssignment.Default
		val.ActionHold = keyAssignment.ActionHold
		val.ActionType = keyAssignment.ActionType
		val.ActionCommand = keyAssignment.ActionCommand
		val.IsMacro = keyAssignment.IsMacro
		val.OnRelease = keyAssignment.OnRelease
		d.KeyAssignment[keyIndex] = val
		d.saveKeyAssignments()
		d.setupKeyAssignment()
		return 1
	}
	return 0
}

func (d *Device) saveKeyAssignments() {
	keyAssignmentsFile := pwd + d.keyAssignmentFile
	if len(d.DeviceProfile.KeyAssignmentHash) > 0 {
		fileFormat := fmt.Sprintf("/database/key-assignments/%s.json", d.DeviceProfile.KeyAssignmentHash)
		keyAssignmentsFile = pwd + fileFormat
	}

	if err := common.SaveJsonData(keyAssignmentsFile, d.KeyAssignment); err != nil {
		logger.Log(logger.Fields{"error": err, "location": keyAssignmentsFile}).Error("Unable to write key assignment data")
		return
	}
}

// loadKeyAssignments will load custom key assignments
func (d *Device) loadKeyAssignments() {
	if d.DeviceProfile == nil {
		return
	}
	keyAssignmentsFile := pwd + d.keyAssignmentFile
	if len(d.DeviceProfile.KeyAssignmentHash) > 0 {
		fileFormat := fmt.Sprintf("/database/key-assignments/%s.json", d.DeviceProfile.KeyAssignmentHash)
		keyAssignmentsFile = pwd + fileFormat
	}

	if common.FileExists(keyAssignmentsFile) {
		file, err := os.Open(keyAssignmentsFile)
		if err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": keyAssignmentsFile}).Warn("Unable to load JSON file")
			return
		}

		if err = json.NewDecoder(file).Decode(&d.KeyAssignment); err != nil {
			logger.Log(logger.Fields{"error": err, "serial": d.Serial, "location": keyAssignmentsFile}).Warn("Unable to decode key assignments JSON")
			return
		}

		err = file.Close()
		if err != nil {
			logger.Log(logger.Fields{"location": keyAssignmentsFile, "serial": d.Serial}).Warn("Failed to close file handle")
		}
	} else {
		var keyAssignment = map[int]inputmanager.KeyAssignment{
			2: {
				Name:          "Scroll Press",
				Default:       true,
				ActionType:    0,
				ActionCommand: 0,
				ActionHold:    false,
			},
		}

		if err := common.SaveJsonData(keyAssignmentsFile, keyAssignment); err != nil {
			logger.Log(logger.Fields{"error": err, "location": keyAssignmentsFile}).Error("Unable to save key assignments data")
			return
		}
		d.KeyAssignment = keyAssignment
	}
}

// setEqualizer will set audio equalizer
func (d *Device) setEqualizer() {
	if d.DeviceProfile == nil {
		return
	}

	if d.DeviceProfile.Equalizers == nil {
		return
	}

	if !audio.GetAudio().Enabled {
		return
	}

	for k, v := range d.DeviceProfile.Equalizers {
		audio.SetBand(k, v.Value)
	}
}

// GetEqualizers will return equalizers
func (d *Device) GetEqualizers() interface{} {
	if d.DeviceProfile == nil || d.DeviceProfile.Equalizers == nil {
		return nil
	}
	return d.DeviceProfile.Equalizers
}

// UpdateEqualizer will update device equalizer
func (d *Device) UpdateEqualizer(values map[int]float64) uint8 {
	tmp := map[int]float64{}

	if d.DeviceProfile == nil || d.DeviceProfile.Equalizers == nil {
		return 0
	}

	updated := 0

	for key, value := range values {
		if key < 1 || key > 10 {
			continue
		}

		if value > 12 || value < -12 {
			value = 0
		}

		equalizer, ok := d.DeviceProfile.Equalizers[key]
		if !ok {
			continue
		}

		if equalizer.Value == value {
			continue
		}

		equalizer.Value = value
		d.DeviceProfile.Equalizers[key] = equalizer

		tmp[key] = value
		updated++
	}

	if updated > 0 {
		d.saveDeviceProfile()
		if len(tmp) > 0 && audio.GetAudio().Enabled {
			for k, v := range tmp {
				audio.SetBand(k, v)
			}
		}
		return 1
	} else {
		return 2
	}
}

// UpdateSidetone will update device side tone
func (d *Device) UpdateSidetone(value int) uint8 {
	if d.DeviceProfile != nil {
		d.DeviceProfile.SideTone = value
		d.saveDeviceProfile()
		d.configureHeadset()
		return 1
	}
	return 0
}

// UpdateSidetoneValue will update device sidetone value
func (d *Device) UpdateSidetoneValue(value int) uint8 {
	if d.DeviceProfile != nil {
		if d.DeviceProfile.SideTone == 1 {
			d.DeviceProfile.SideToneValue = value
			d.saveDeviceProfile()
			d.configureHeadset()
			return 1
		} else {
			return 2
		}
	}
	return 0
}

// UpdateSleepTimer will update device sleep timer
func (d *Device) UpdateSleepTimer(minutes int) uint8 {
	if d.DeviceProfile != nil {
		d.DeviceProfile.SleepMode = minutes
		d.saveDeviceProfile()
		d.setSleepTimer()
		return 1
	}
	return 0
}

// setSleepTimer will set device sleep timer
func (d *Device) setSleepTimer() uint8 {
	if d.Exit {
		return 0
	}
	if d.DeviceProfile != nil {
		if d.DeviceProfile.SleepMode == 0 {
			_, err := d.transfer(cmdOpenSleepWriteEndpoint, cmdDisable)
			if err != nil {
				logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Warn("Unable to change device sleep timer")
				return 0
			}
			return 1
		} else {
			_, err := d.transfer(cmdOpenSleepWriteEndpoint, cmdEnable)
			if err != nil {
				logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Warn("Unable to change device sleep timer")
				return 0
			}

			buf := make([]byte, 4)
			sleep := d.DeviceProfile.SleepMode * (60 * 1000)
			binary.LittleEndian.PutUint32(buf, uint32(sleep))

			_, err = d.transfer(cmdSleep, buf)
			if err != nil {
				logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Warn("Unable to change device sleep timer")
				return 0
			}
			return 1
		}
	}
	return 0
}

// loadDeviceProfiles will load custom user profiles
func (d *Device) loadDeviceProfiles() {
	profileList := make(map[string]*DeviceProfile)
	userProfileDirectory := pwd + "/database/profiles/"

	files, err := os.ReadDir(userProfileDirectory)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "location": userProfileDirectory, "serial": d.Serial}).Error("Unable to read content of a folder")
		return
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
	d.rebuildProfileOrder()
	d.getDeviceProfile()
}

// rebuildProfileOrder will return profile order
func (d *Device) rebuildProfileOrder() {
	d.ProfileOrder = d.ProfileOrder[:0]
	for name := range d.UserProfiles {
		d.ProfileOrder = append(d.ProfileOrder, name)
	}
	sort.Strings(d.ProfileOrder)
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

// ControlDeviceRgb will change device brightness via schedulerSchedulerBrightness
func (d *Device) ControlDeviceRgb(value bool) {
	if d.DeviceProfile == nil {
		return
	}

	d.DeviceProfile.RgbOff = value
	d.saveDeviceProfile()
}

// setupKeyAssignment will write key assignment to the device.
func (d *Device) setupKeyAssignment() {
	if d.Exit {
		return
	}
	_, err := d.transfer(cmdOpenWriteEndpoint, nil)
	if err != nil {
		logger.Log(logger.Fields{"error": err, "vendorId": d.VendorId}).Error("Unable to open write endpoint")
		return
	}
}

// transfer will send data to a device and retrieve device output
func (d *Device) transfer(endpoint, buffer []byte) ([]byte, error) {
	d.dev.Mutex.Lock()
	defer d.dev.Mutex.Unlock()

	bufferW := make([]byte, bufferSizeWrite)
	bufferW[1] = 0x02
	bufferW[2] = d.Endpoint
	endpointHeaderPosition := bufferW[headerSize : headerSize+len(endpoint)]
	copy(endpointHeaderPosition, endpoint)
	if len(buffer) > 0 {
		copy(bufferW[headerSize+len(endpoint):headerSize+len(endpoint)+len(buffer)], buffer)
	}

	reports := make([]byte, 1)
	err := d.dev.Dev.SetNonblock(true)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to SetNonblock")
	}

	for {
		n, e := d.dev.Dev.Read(reports)
		if e != nil {
			if n < 0 {
				//
			}
			if e == hid.ErrTimeout || n == 0 {
				break
			}
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	err = d.dev.Dev.SetNonblock(false)
	if err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Unable to SetNonblock")
	}

	bufferR := make([]byte, bufferSize)

	if _, err := d.dev.Dev.Write(bufferW); err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to write to a device")
		return bufferR, err
	}

	if _, err := d.dev.Dev.ReadWithTimeout(bufferR, 100*time.Millisecond); err != nil {
		logger.Log(logger.Fields{"error": err, "serial": d.Serial}).Error("Unable to read data from device")
		return bufferR, err
	}
	return bufferR, nil
}

// NotifyMuteChanged will change mute status
func (d *Device) NotifyMuteChanged(status byte) {
	d.MuteStatus = status

	// TO-DO: This probably needs more work...
	if err := common.MuteWithPulseAudio(); err == nil {
		return
	}
	if err := common.MuteWithALSA(); err == nil {
		return
	}
	logger.Log(logger.Fields{"serial": d.Serial}).Warn("Unable to change mute state via pulse or alsa")
}

// ModifyBatteryLevel will modify battery level
func (d *Device) ModifyBatteryLevel(batteryLevel uint16) {
	d.BatteryLevel = batteryLevel
	stats.UpdateBatteryStats(d.Serial, d.Product, d.BatteryLevel, 2)
}

// addToMacroTracker adds or updates an entry in MacroTracker
func (d *Device) addToMacroTracker(key int, value uint16) {
	d.macroMutex.Lock()
	defer d.macroMutex.Unlock()

	if d.MacroTracker == nil {
		d.MacroTracker = make(map[int]uint16)
	}
	d.MacroTracker[key] = value
}

// deleteFromMacroTracker deletes an entry from MacroTracker
func (d *Device) deleteFromMacroTracker(key int) {
	d.macroMutex.Lock()
	defer d.macroMutex.Unlock()

	if d.MacroTracker == nil || len(d.MacroTracker) == 0 {
		return
	}
	delete(d.MacroTracker, key)
}

// releaseMacroTracker will release current MacroTracker
func (d *Device) releaseMacroTracker() {
	d.macroMutex.Lock()
	if d.MacroTracker == nil {
		d.macroMutex.Unlock()
		return
	}
	keys := make([]int, 0, len(d.MacroTracker))
	for key := range d.MacroTracker {
		keys = append(keys, key)
	}
	sort.Ints(keys)
	d.macroMutex.Unlock()

	for _, key := range keys {
		inputmanager.InputControlKeyboardHold(d.MacroTracker[key], false)
		d.deleteFromMacroTracker(key)
	}
}

// TriggerKeyAssignment will trigger key assignment if defined
func (d *Device) TriggerKeyAssignment(value uint8) {
	var bitDiff = value ^ d.ModifierIndex
	var pressedKeys = bitDiff & value
	var releasedKeys = bitDiff & ^value
	d.ModifierIndex = value

	for keys := pressedKeys | releasedKeys; keys != 0; {
		bitIdx := bits.TrailingZeros8(keys)
		mask := uint8(1) << bitIdx
		keys &^= mask

		isPressed := pressedKeys&mask != 0
		isReleased := releasedKeys&mask != 0

		val, ok := d.KeyAssignment[int(mask)]
		if !ok {
			continue
		}

		if val.OnRelease {
			isPressed, isReleased = isReleased, isPressed
		}

		if isReleased {
			// Check if we have any queue in macro tracker. If yes, release those keys
			if len(d.MacroTracker) > 0 {
				d.releaseMacroTracker()
			}

			if val.Default || !val.ActionHold {
				continue
			}
			switch val.ActionType {
			case 1, 3:
				inputmanager.InputControlKeyboardHold(val.ActionCommand, false)
			case 9:
				inputmanager.InputControlMouseHold(val.ActionCommand, false)
			}
		}

		if isPressed {
			if val.Default {
				continue
			}

			switch val.ActionType {
			case 1, 3:
				if val.ActionHold {
					inputmanager.InputControlKeyboardHold(val.ActionCommand, true)
				} else {
					inputmanager.InputControlKeyboard(val.ActionCommand, false)
				}
				break
			case 9:
				if val.ActionHold {
					inputmanager.InputControlMouseHold(val.ActionCommand, true)
				} else {
					inputmanager.InputControlMouse(val.ActionCommand)
				}
				break
			case 10:
				macroProfile := macro.GetProfile(int(val.ActionCommand))
				if macroProfile == nil {
					logger.Log(logger.Fields{"serial": d.Serial}).Error("Invalid macro profile")
					return
				}
				for i := 0; i < len(macroProfile.Actions); i++ {
					if v, valid := macroProfile.Actions[i]; valid {
						// Add to macro tracker for easier release
						if v.ActionHold {
							d.addToMacroTracker(i, v.ActionCommand)
						}

						switch v.ActionType {
						case 1, 3:
							inputmanager.InputControlKeyboard(v.ActionCommand, v.ActionHold)
						case 9:
							inputmanager.InputControlMouse(v.ActionCommand)
						case 5:
							if v.ActionDelay > 0 {
								time.Sleep(time.Duration(v.ActionDelay) * time.Millisecond)
							}
						case 6:
							if v.ActionRepeat > 0 {
								for z := 0; z < int(v.ActionRepeat); z++ {
									inputmanager.InputControlKeyboardText(v)
									if v.ActionRepeatDelay > 0 && v.ActionRepeat > 1 {
										time.Sleep(time.Duration(v.ActionRepeatDelay) * time.Millisecond)
									}
								}
							} else {
								inputmanager.InputControlKeyboardText(v)
							}
						case 20:
							if v.ActionRepeat > 0 && !v.ActionHold {
								d.stopRepeatMutex.Lock()
								if d.stopRepeat != nil {
									close(d.stopRepeat)
								}

								d.stopRepeat = make(chan struct{})
								localStop := d.stopRepeat
								d.stopRepeatMutex.Unlock()

								go func() {
									for z := 0; z < int(v.ActionRepeat); z++ {
										select {
										case <-localStop:
											return
										default:
											if v.MousePositionAbsolute {
												inputmanager.InputControlMoveAbsolute(int32(v.MousePositionX), int32(v.MousePositionY))
											} else {
												inputmanager.InputControlMove(int32(v.MousePositionX), int32(v.MousePositionY))
											}
										}
										if v.ActionRepeatDelay > 0 && v.ActionRepeat > 1 {
											time.Sleep(time.Duration(v.ActionRepeatDelay) * time.Millisecond)
										}
									}
								}()
							} else {
								if v.MousePositionAbsolute {
									inputmanager.InputControlMoveAbsolute(int32(v.MousePositionX), int32(v.MousePositionY))
								} else {
									inputmanager.InputControlMove(int32(v.MousePositionX), int32(v.MousePositionY))
								}
							}
						}
					}
				}
				break
			case 11:
				d.rotateDeviceProfile()
				break
			}
		}
	}
}
