package battery

// Package: battery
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
	"sync"
	"syscall"
	"time"
)

const (
	uhidStart          = 2
	uhidStop           = 3
	uhidGetReport      = 9
	uhidGetReportReply = 10
	uhidCreate         = 11
	uhidInput          = 12
	uhidSetReport      = 13
	uhidSetReportReply = 14
	eventSize          = 4380
)

var lifecycle struct {
	sync.Mutex
	stop chan struct{}
	done chan struct{}
}

type virtualDevice struct {
	fd         int
	data       stats.BatteryStats
	ready      bool
	sent       bool
	lastReport [3]byte
	lastSent   time.Time
	created    time.Time
}

// Init will initialize battery integration
func Init() {
	lifecycle.Lock()
	defer lifecycle.Unlock()
	if !config.GetConfig().EnableBatteryIntegration || lifecycle.stop != nil {
		return
	}
	lifecycle.stop = make(chan struct{})
	lifecycle.done = make(chan struct{})
	go run(lifecycle.stop, lifecycle.done)
}

// Stop will stop battery integration and remove virtual devices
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

// run will synchronize battery stats and process virtual device events
func run(stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	devices := make(map[string]*virtualDevice)
	retry := make(map[string]time.Time)

	defer func() {
		for _, d := range devices {
			err := syscall.Close(d.fd)
			if err != nil {
				logger.Log(logger.Fields{"error": err}).Error("Failed to close device")
			}
		}
	}()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	var nextSnapshot time.Time
	var nextWarning time.Time

	warn := func(serial string, err error, now time.Time) {
		if !now.Before(nextWarning) {
			logger.Log(logger.Fields{"serial": serial, "error": err}).Warn("Battery integration: check /dev/uhid permissions and kernel UHID support")
			nextWarning = now.Add(time.Minute)
		}
	}

	for {
		select {
		case <-stop:
			return
		case now := <-ticker.C:
			if !now.Before(nextSnapshot) {
				snapshot := stats.GetBatteryStats()
				for serial, d := range devices {
					data, ok := snapshot[serial]
					if !ok || !data.Connected || data.Level > 100 || data.Device == "" || data.Device != d.data.Device || data.DeviceType != d.data.DeviceType {
						err := syscall.Close(d.fd)
						if err != nil {
							logger.Log(logger.Fields{"error": err}).Error("Failed to close device")
						}
						delete(devices, serial)
					}
				}

				for serial := range retry {
					if data, ok := snapshot[serial]; !ok || !data.Connected {
						delete(retry, serial)
					}
				}

				for serial, data := range snapshot {
					if !data.Connected || data.Level > 100 || data.Device == "" || serial == "" || data.DeviceType > 3 {
						continue
					}

					if d, ok := devices[serial]; ok {
						d.data = data
						continue
					}

					if now.Before(retry[serial]) {
						continue
					}

					d, err := createDevice(serial, data)
					if err != nil {
						retry[serial] = now.Add(30 * time.Second)
						warn(serial, err, now)
						continue
					}

					devices[serial] = d
					delete(retry, serial)
				}

				nextSnapshot = now.Add(time.Second)
			}
			for serial, d := range devices {
				err := d.processEvents()
				if err == nil && !d.ready && now.Sub(d.created) > 10*time.Second {
					err = fmt.Errorf("UHID device did not start")
				}

				report := batteryReport(d.data)
				if err == nil && d.ready && (!d.sent || report != d.lastReport || now.Sub(d.lastSent) >= 30*time.Second) {
					ev := event(uhidInput)
					binary.NativeEndian.PutUint16(ev[4:6], uint16(len(report)))
					copy(ev[6:], report[:])
					err = writeEvent(d.fd, ev)
					if err == nil {
						d.sent = true
						d.lastReport = report
						d.lastSent = now
					}
				}

				if err != nil {
					err := syscall.Close(d.fd)
					if err != nil {
						logger.Log(logger.Fields{"error": err}).Error("Failed to close device")
					}
					delete(devices, serial)
					retry[serial] = now.Add(30 * time.Second)
					warn(serial, err, now)
				}
			}
		}
	}
}

// event will create a UHID event buffer for the given event type
func event(kind uint32) []byte {
	ev := make([]byte, eventSize)
	binary.NativeEndian.PutUint32(ev[:4], kind)
	return ev
}

// writeEvent will write a complete UHID event to the device
func writeEvent(fd int, ev []byte) error {
	for {
		n, err := syscall.Write(fd, ev)
		if errors.Is(err, syscall.EINTR) {
			continue
		}

		if err != nil {
			return err
		}

		if n != len(ev) {
			return io.ErrShortWrite
		}

		return nil
	}
}

// createDevice will create a virtual battery device
func createDevice(serial string, data stats.BatteryStats) (*virtualDevice, error) {
	fd, err := syscall.Open("/dev/uhid", syscall.O_RDWR|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}

	if err = writeEvent(fd, createEvent(serial, data)); err != nil {
		err := syscall.Close(fd)
		if err != nil {
			return nil, err
		}

		return nil, err
	}

	return &virtualDevice{fd: fd, data: data, created: time.Now()}, nil
}

// createEvent will build a UHID device creation event
func createEvent(serial string, data stats.BatteryStats) []byte {
	ev := event(uhidCreate)
	descriptor := reportDescriptor(data.DeviceType)
	identity := fmt.Sprintf("openlinkhub-%x", sha256.Sum256([]byte(serial)))[:59]

	phys := "openlinkhub/battery/"
	if data.DeviceType == 2 {
		phys += "headset/"
	}

	copy(ev[4:131], data.Device)
	copy(ev[132:195], phys+identity[12:])
	copy(ev[196:259], identity)
	binary.NativeEndian.PutUint16(ev[260:262], uint16(len(descriptor)))
	binary.NativeEndian.PutUint16(ev[262:264], 0x06)
	binary.NativeEndian.PutUint32(ev[272:276], 1)
	copy(ev[280:], descriptor)

	return ev
}

// batteryReport will return the battery level and charging report
func batteryReport(data stats.BatteryStats) [3]byte {
	charging := byte(0)
	if data.Charging == 1 {
		charging = 1
	}
	return [3]byte{1, byte(data.Level), charging}
}

// processEvents will process pending UHID events and respond to report requests
func (d *virtualDevice) processEvents() error {
	// Bound work per tick so even a noisy device cannot prevent shutdown.
	for i := 0; i < 32; i++ {
		ev := make([]byte, eventSize)
		n, err := syscall.Read(d.fd, ev)
		if errors.Is(err, syscall.EAGAIN) {
			return nil
		}

		if errors.Is(err, syscall.EINTR) {
			continue
		}

		if err != nil {
			return err
		}

		if n == 0 {
			return io.EOF
		}

		if n < 4 {
			return io.ErrUnexpectedEOF
		}

		switch binary.NativeEndian.Uint32(ev[:4]) {
		case uhidStart:
			d.ready = true
			d.sent = false
		case uhidStop:
			return fmt.Errorf("UHID device stopped")
		case uhidGetReport, uhidSetReport:
			if err := writeEvent(d.fd, reportReply(ev, d.data)); err != nil {
				return err
			}
		}
	}
	return nil
}

// reportReply will build a response to a UHID report request
func reportReply(request []byte, data stats.BatteryStats) []byte {
	kind := binary.NativeEndian.Uint32(request[:4])
	replyKind := uint32(uhidGetReportReply)
	if kind == uhidSetReport {
		replyKind = uhidSetReportReply
	}

	reply := event(replyKind)
	copy(reply[4:8], request[4:8])
	binary.NativeEndian.PutUint16(reply[8:10], uint16(syscall.EOPNOTSUPP))

	if kind == uhidGetReport && request[9] == 2 {
		var report []byte
		switch request[8] {
		case 1:
			battery := batteryReport(data)
			report = battery[:]
		case 2:
			report = []byte{2, 0, 0, 0}
		}

		if report != nil {
			binary.NativeEndian.PutUint16(reply[8:10], 0)
			binary.NativeEndian.PutUint16(reply[10:12], uint16(len(report)))
			copy(reply[12:], report)
		}
	}

	return reply
}

// reportDescriptor will return the HID report descriptor for the device type
func reportDescriptor(deviceType uint8) []byte {
	page := byte(1)
	usage := byte(6)

	switch deviceType {
	case 1:
		usage = 2
	case 2:
		page = 0x0c
		usage = 1
	case 3:
		usage = 5
	}
	descriptor := []byte{
		0x05, page, 0x09, usage, 0xa1, 0x01, 0x85, 0x01, 0x05, 0x06, 0x09, 0x20, 0x15, 0x00, 0x25, 0x64, 0x75, 0x08,
		0x95, 0x01, 0x81, 0x02, 0x05, 0x85, 0x09, 0x44, 0x25, 0x01, 0x81, 0x02, 0x85, 0x02,
	}

	switch deviceType {
	case 1:
		descriptor = append(
			descriptor,
			0x05, 0x09, 0x09, 0x01, 0x81, 0x02, 0x05, 0x01, 0x09, 0x30, 0x09, 0x31, 0x15, 0x81, 0x25, 0x7f,
			0x95, 0x02, 0x81, 0x06,
		)
	case 3:
		descriptor = append(
			descriptor,
			0x05, 0x09, 0x19, 0x01, 0x29, 0x02, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x02, 0x81, 0x02,
			0x75, 0x06, 0x95, 0x01, 0x81, 0x03, 0x05, 0x01, 0x09, 0x30, 0x09, 0x31, 0x15, 0x81, 0x25, 0x7f, 0x75, 0x08,
			0x95, 0x02, 0x81, 0x02,
		)
	case 2:
		descriptor = append(descriptor, 0x05, 0x0c, 0x09, 0xe2, 0x81, 0x02, 0x95, 0x02, 0x81, 0x03)
	default:
		descriptor = append(
			descriptor,
			0x05, 0x07, 0x19, 0x00, 0x29, 0xe7, 0x15, 0x00, 0x26, 0xe7, 0x00, 0x75, 0x08, 0x95, 0x03, 0x81, 0x00)
	}

	return append(descriptor, 0xc0)
}
