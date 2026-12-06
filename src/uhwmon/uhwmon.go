package uhwmon

// Package: uhwmon
// Author: Nikola Jurkovic
// License: GPL-3.0 or later

import (
	"OpenLinkHub/src/config"
	"OpenLinkHub/src/logger"
	"OpenLinkHub/src/stats"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	devicePath   = "/dev/uhwmon"
	abiVersion   = 2
	create       = 1
	update       = 2
	temperature  = 1
	fan          = 2
	maxSensors   = 64
	maxDevices   = 32
	expiry       = 10 * time.Second
	staleRemoval = 30 * time.Second
	retryDelay   = 30 * time.Second
)

var lifecycle struct {
	sync.Mutex
	stop chan struct{}
	done chan struct{}
}

type sensor struct {
	channel int
	kind    uint32
	label   string
}

type measurement struct {
	sensor
	value int64
	valid bool
}

type virtualDevice struct {
	file    io.WriteCloser
	sensors []sensor
}

// Init will initialize hwmon integration.
func Init() {
	lifecycle.Lock()
	defer lifecycle.Unlock()
	
	if !config.GetConfig().EnableHwmon || lifecycle.stop != nil {
		return
	}

	lifecycle.stop = make(chan struct{})
	lifecycle.done = make(chan struct{})
	go run(lifecycle.stop, lifecycle.done)
}

// Stop will stop hwmon integration and remove virtual devices.
func Stop() {
	lifecycle.Lock()
	defer lifecycle.Unlock()

	if lifecycle.stop == nil {
		return
	}

	close(lifecycle.stop)
	<-lifecycle.done
	lifecycle.stop = nil
	lifecycle.done = nil
}

// run will synchronize hardware statistics with the kernel once per second.
func run(stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	devices := make(map[string]*virtualDevice)
	retry := make(map[string]time.Time)

	defer func() {
		for _, d := range devices {
			closeDevice(d)
		}
	}()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	var nextWarning time.Time
	warn := func(name string, err error) {
		now := time.Now()
		if !now.Before(nextWarning) {
			logger.Log(logger.Fields{"device": name, "error": err}).Warn("HWMON integration: check /dev/uhwmon permissions, ABI and resource limits")
			nextWarning = now.Add(time.Minute)
		}
	}

	for {
		select {
		case <-stop:
			return
		default:
		}
		snapshot := stats.GetAIOStats()
		synchronize(devices, retry, collect(snapshot, time.Now()), time.Now(), openDevice, warn)
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
	}
}

// collect will build deterministic sensor groups from the statistics snapshot.
func collect(snapshot map[string]stats.DeviceList, now time.Time) map[string][]measurement {
	groups := make(map[string][]measurement)
	for serial, list := range snapshot {
		if serial == "" {
			continue
		}

		channels := make([]int, 0, len(list.Devices))
		for channel := range list.Devices {
			channels = append(channels, channel)
		}
		sort.Ints(channels)

		readings := make([]measurement, 0, len(channels)*2)
		for _, channel := range channels {
			data := list.Devices[channel]
			age := now.Sub(data.UpdatedAt)
			if data.UpdatedAt.IsZero() || age >= staleRemoval {
				continue
			}

			fresh := age >= 0 && age < expiry
			label := sensorLabel(data)

			if supported(data.TemperatureString) {
				v := math.Round(float64(data.Temperature) * 1000)
				valid := fresh && !math.IsNaN(v) && !math.IsInf(v, 0) && v >= math.MinInt32 && v <= math.MaxInt32
				m := measurement{sensor: sensor{channel, temperature, label}, valid: valid}
				if valid {
					m.value = int64(v)
				}
				readings = append(readings, m)
			}

			if supported(data.Speed) {
				valid := fresh && data.RPM >= 0 && int64(data.RPM) <= math.MaxInt32
				m := measurement{sensor: sensor{channel, fan, label}, valid: valid}
				if valid {
					m.value = int64(data.RPM)
				}
				readings = append(readings, m)
			}
		}

		for part, offset := 0, 0; offset < len(readings); part, offset = part+1, offset+maxSensors {
			end := min(offset+maxSensors, len(readings))
			groups[deviceName(serial, part)] = readings[offset:end]
		}
	}
	return groups
}

// supported will identify a measurement supplied by a stats producer.
func supported(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "n/a", "na", "-", "--", "unknown", "not available", "unsupported":
		return false
	default:
		return true
	}
}

// sensorLabel will produce a nonempty kernel-compatible UTF-8 label.
func sensorLabel(data stats.Device) string {
	label := strings.TrimSpace(data.Label)
	if label == "" || strings.EqualFold(label, "Set Label") {
		label = strings.TrimSpace(data.Device)
	}

	label = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, label)

	label = strings.TrimSpace(label)
	if label == "" {
		label = "Channel"
	}

	limit := 63
	if len(label) > limit {
		label = label[:limit]
		for !utf8.ValidString(label) && len(label) > 0 {
			label = label[:len(label)-1]
		}
	}

	return label
}

// deviceName will generate a stable name using the serial and group index.
func deviceName(serial string, part int) string {
	hash := sha256.Sum256([]byte(serial))
	return fmt.Sprintf("openlinkhub_%x_%d", hash[:16], part)
}

// synchronize will create, update and remove devices without recreating unchanged schemas.
func synchronize(devices map[string]*virtualDevice, retry map[string]time.Time, groups map[string][]measurement, now time.Time, open func(string, []sensor) (io.WriteCloser, error), warn func(string, error)) {
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)

	if len(names) > maxDevices {
		for _, name := range names[maxDevices:] {
			delete(groups, name)
		}
		names = names[:maxDevices]
		warn("", fmt.Errorf("more than %d HWMON registrations required", maxDevices))
	}

	for name, d := range devices {
		readings, ok := groups[name]
		if !ok || !slices.Equal(d.sensors, schema(readings)) {
			closeDevice(d)
			delete(devices, name)
		}
	}

	for name := range retry {
		if _, ok := groups[name]; !ok {
			delete(retry, name)
		}
	}

	for _, name := range names {
		readings := groups[name]
		d := devices[name]
		if d == nil {
			if now.Before(retry[name]) {
				continue
			}
			sensors := schema(readings)
			file, err := open(name, sensors)
			if err != nil {
				retry[name] = now.Add(retryDelay)
				warn(name, err)
				continue
			}
			d = &virtualDevice{file: file, sensors: sensors}
			devices[name] = d
			delete(retry, name)
		}

		if err := writeMessage(d.file, updateMessage(readings)); err != nil {
			closeDevice(d)
			delete(devices, name)
			retry[name] = now.Add(retryDelay)
			warn(name, err)
		}
	}
}

func schema(readings []measurement) []sensor {
	result := make([]sensor, len(readings))
	for i, m := range readings {
		result[i] = m.sensor
	}

	return result
}

func closeDevice(d *virtualDevice) {
	if err := d.file.Close(); err != nil {
		logger.Log(logger.Fields{"error": err}).Error("Failed to close HWMON device")
	}
}

// openDevice will open one descriptor and register its immutable sensor definitions.
func openDevice(name string, sensors []sensor) (io.WriteCloser, error) {
	f, err := os.OpenFile(devicePath, os.O_WRONLY, 0)
	if err != nil {
		return nil, err
	}

	if err = writeMessage(f, createMessage(name, sensors)); err != nil {
		_ = f.Close()
		return nil, err
	}

	return f, nil
}

// writeMessage must send the complete ABI message in one write.
func writeMessage(w io.Writer, message []byte) error {
	for {
		n, err := w.Write(message)
		if n == 0 && errors.Is(err, syscall.EINTR) {
			continue
		}

		if err != nil {
			return err
		}

		if n != len(message) {
			return io.ErrShortWrite
		}

		return nil
	}
}

// header will encode the documented native-endian UHWMON ABI v2 header.
func header(message []byte, operation uint32, count int, reserved uint32) {
	binary.NativeEndian.PutUint32(message[0:4], abiVersion)
	binary.NativeEndian.PutUint32(message[4:8], operation)
	binary.NativeEndian.PutUint32(message[8:12], uint32(count))
	binary.NativeEndian.PutUint32(message[12:16], reserved)
}

func createMessage(name string, sensors []sensor) []byte {
	message := make([]byte, 80+72*len(sensors))
	header(message, create, len(sensors), uint32(expiry/time.Millisecond))

	copy(message[16:79], name)
	for i, s := range sensors {
		offset := 80 + 72*i
		binary.NativeEndian.PutUint32(message[offset:offset+4], s.kind)
		copy(message[offset+8:offset+71], s.label)
	}

	return message
}

func updateMessage(readings []measurement) []byte {
	message := make([]byte, 24+8*len(readings))
	header(message, update, len(readings), 0)

	var valid uint64
	for i, m := range readings {
		if m.valid {
			valid |= uint64(1) << i
			binary.NativeEndian.PutUint64(message[24+i*8:32+i*8], uint64(m.value))
		}
	}

	binary.NativeEndian.PutUint64(message[16:24], valid)
	return message
}
