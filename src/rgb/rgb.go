package rgb

// Package: rgb
// Author: Nikola Jurkovic
// License: GPL-3.0 or later

import (
	"OpenLinkHub/src/common"
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"sort"
	"time"
)

type HSL struct {
	H, S, L float64
}

type Color struct {
	Red         float64 `json:"red"`
	Green       float64 `json:"green"`
	Blue        float64 `json:"blue"`
	Brightness  float64 `json:"brightness"`
	Position    float64 `json:"position"`
	Temperature float64 `json:"temperature"`
	Hex         string
}

type RGB struct {
	Device       string             `json:"device"`
	DefaultColor Color              `json:"defaultColor"`
	Profiles     map[string]Profile `json:"profiles"`
}

type Profile struct {
	Speed           float64       `json:"speed"`
	Brightness      float64       `json:"brightness"`
	Smoothness      int           `json:"smoothness"`
	StartColor      Color         `json:"start"`
	MiddleColor     Color         `json:"middle,omitempty"`
	EndColor        Color         `json:"end"`
	Gradients       map[int]Color `json:"gradients"`
	MinTemp         float64       `json:"minTemp"`
	MaxTemp         float64       `json:"maxTemp"`
	ProfileName     string        `json:"profileName"`
	AlternateColors bool          `json:"alternateColors"`
	RgbDirection    byte          `json:"rgbDirection"`
	PerLed          bool          `json:"perLed"`
	Version         int           `json:"version"`
}

type LastCycle struct {
	RGBStartColor *Color
	RGBEndColor   *Color
	LastCycle     int
}

// EffectState holds per-LED effect state that must survive between frames
type EffectState struct {
	Twinkle       []float64
	TwinkleHue    []float64
	TwinkleRising []bool
	StormFlash    []float64
}

type ActiveRGB struct {
	LightChannels          int
	Smoothness             int
	RgbModeSpeed           float64
	RGBEndColor            *Color
	RGBStartColor          *Color
	RGBMiddleColor         *Color
	PreviousColor          *Color
	Gradients              []Color
	GradientList           map[int]Color
	RGBBrightness          float64
	RgbLoopDuration        time.Duration
	RGBCustomColor         bool
	lightChannelsPerDevice map[int][]int
	Exit                   chan bool
	Output                 []byte
	Raw                    map[int][]byte
	Phase                  int
	TempColor              *Color
	HasLCD                 bool
	IsAIO                  bool
	MinTemp                float64
	MaxTemp                float64
	Inverted               bool
	Buffer                 []byte
	ColorOffset            int
	PreviousTemp           float64
	TempAlpha              float64
	ChannelId              int
	LastCycle              map[int]*LastCycle
	State                  *EffectState
}

func (r *ActiveRGB) effectState() *EffectState {
	if r.State == nil {
		r.State = &EffectState{}
	}
	return r.State
}

var (
	rgb        RGB
	profileOff = Profile{
		Speed:       0,
		Brightness:  0,
		Smoothness:  0,
		StartColor:  Color{Red: 0, Green: 0, Blue: 0, Brightness: 0},
		MiddleColor: Color{Red: 0, Green: 0, Blue: 0, Brightness: 0},
		EndColor:    Color{Red: 0, Green: 0, Blue: 0, Brightness: 0},
	}
	globalRand = rand.New(rand.NewSource(time.Now().UnixNano()))
)

// GetRGB will return RGB
func GetRGB() RGB {
	return rgb
}

// Init will initialize RGB configuration
func Init() {
	pwd, _ := os.Getwd()
	cfg := pwd + "/database/rgb.json"
	f, err := os.Open(cfg)
	if err != nil {
		panic(err.Error())
	}
	if err = json.NewDecoder(f).Decode(&rgb); err != nil {
		panic(err.Error())
	}

	// Off profile to disable RGB
	rgb.Profiles["off"] = profileOff
}

// GetRgbProfile will return Profile struct
func GetRgbProfile(profile string) *Profile {
	if val, ok := rgb.Profiles[profile]; ok {
		return &val
	}
	return nil
}

// GetRgbProfiles will return all RGB profiles
func GetRgbProfiles() map[string]Profile {
	return rgb.Profiles
}

// interpolateColor performs linear interpolation between two colors
func interpolateColor(c1, c2 *Color, t, bts float64) *Color {
	color := Color{
		Red:   common.Lerp(c1.Red, c2.Red, t),
		Green: common.Lerp(c1.Green, c2.Green, t),
		Blue:  common.Lerp(c1.Blue, c2.Blue, t),
	}
	color.Brightness = bts
	modify := ModifyBrightness(color)
	return modify
}

// interpolateColor blends two colors based on a weight factor `t` (0.0 to 1.0)
func interpolateColors(c1, c2 *Color, t, bts float64) Color {
	r := uint8(c1.Red*(1-t) + c2.Red*t)
	g := uint8(c1.Green*(1-t) + c2.Green*t)
	b := uint8(c1.Blue*(1-t) + c2.Blue*t)

	color := Color{Red: float64(r), Green: float64(g), Blue: float64(b)}
	color.Brightness = bts
	modify := ModifyBrightness(color)
	return *modify
}

// interpolateColorsWithBrightness blends two colors based on a weight factor `t` (0.0 to 1.0) and their brightness
func interpolateColorsWithBrightness(c1, c2 Color, t float64) Color {
	// Interpolate brightness first
	bts := c1.Brightness*(1-t) + c2.Brightness*t

	// Apply brightness to RGB of each color
	r1 := c1.Red * c1.Brightness
	g1 := c1.Green * c1.Brightness
	b1 := c1.Blue * c1.Brightness

	r2 := c2.Red * c2.Brightness
	g2 := c2.Green * c2.Brightness
	b2 := c2.Blue * c2.Brightness

	// Interpolate RGB linearly
	r := r1*(1-t) + r2*t
	g := g1*(1-t) + g2*t
	b := b1*(1-t) + b2*t

	// Create final color
	color := Color{Red: r, Green: g, Blue: b, Brightness: bts}

	return *ModifyBrightness(color)
}

// interpolate function to calculate the intermediate color
func interpolate(
	r1,
	g1,
	b1,
	r2,
	g2,
	b2 float64,
	fraction float64,
) (int, int, int) {
	r := r1 + fraction*(r2-r1)
	g := g1 + fraction*(g2-g1)
	b := b1 + fraction*(b2-b1)
	return int(r * 255), int(g * 255), int(b * 255)
}

// wrapDistance calculates the shortest circular distance between two positions
func wrapDistance(a, b float64) float64 {
	d := math.Abs(a - b)
	if d > 0.5 {
		d = 1.0 - d
	}
	return d
}

// arcMask returns a smooth brightness multiplier [0.0, 1.0] for a light at the given position
func arcMask(position, center, width float64) float64 {
	d := wrapDistance(position, center)
	if d >= width {
		return 0.0
	}

	x := d / width
	return 0.5 * (1.0 + math.Cos(math.Pi*x))
}

// lerpColor linearly interpolates between two colors by factor t
func lerpColor(c1, c2 Color, t float64) (int, int, int) {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}

	r := lerp(c1.Red, c2.Red, t)
	g := lerp(c1.Green, c2.Green, t)
	b := lerp(c1.Blue, c2.Blue, t)

	return int(math.Round(r)), int(math.Round(g)), int(math.Round(b))
}

// clampFloat01 will clamp float64 from 0 to 1
func clampFloat01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func random01(values ...float64) float64 {
	sum := 0.0
	for i, v := range values {
		sum += math.Sin(v*12.9898+float64(i)*78.233) * 43758.5453
	}
	return math.Abs(math.Mod(sum, 1.0))
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// New will create new ActiveRGB struct for RGB control
func New(
	lightChannels int,
	rgbModeSpeed float64,
	RGBStartColor *Color,
	RGBEndColor *Color,
	RGBBrightness float64,
	smoothness int,
	rgbLoopDuration time.Duration,
	RGBCustomColor bool,
) *ActiveRGB {
	return &ActiveRGB{
		LightChannels:   lightChannels,
		Smoothness:      smoothness,
		RgbModeSpeed:    rgbModeSpeed,
		RGBStartColor:   RGBStartColor,
		RGBEndColor:     RGBEndColor,
		RGBBrightness:   RGBBrightness,
		RgbLoopDuration: rgbLoopDuration,
		RGBCustomColor:  RGBCustomColor,
		Exit:            make(chan bool),
	}
}

func Exit() *ActiveRGB {
	lastCycle := map[int]*LastCycle{}
	for i := 0; i < 64; i++ {
		lastCycle[i] = &LastCycle{}
	}
	return &ActiveRGB{
		Exit:      make(chan bool),
		LastCycle: lastCycle,
	}
}

// Stop will send command to exit RGB for {} loop
func (r *ActiveRGB) Stop() {
	r.Exit <- true
	close(r.Exit)
}

// GenerateRandomColor will generate random color with provided bts as brightness
func GenerateRandomColor(bts float64) *Color {
	r := rand.Intn(256) // Random value between 0 and 255
	g := rand.Intn(256) // Random value between 0 and 255
	b := rand.Intn(256) // Random value between 0 and 255

	color := &Color{
		Red:        float64(r),
		Green:      float64(g),
		Blue:       float64(b),
		Brightness: bts,
	}
	return ModifyBrightness(*color)
}

// GenerateRandomColorSeeded will generate a random color based on a seed
func GenerateRandomColorSeeded(seed int64, bts float64) *Color {
	rnd := rand.New(rand.NewSource(seed)) // Create a deterministic RNG with seed
	r := rnd.Intn(256)
	g := rnd.Intn(256)
	b := rnd.Intn(256)

	color := &Color{
		Red:        float64(r),
		Green:      float64(g),
		Blue:       float64(b),
		Brightness: bts,
	}
	return ModifyBrightness(*color)
}

// ModifyBrightness will modify color brightness
func ModifyBrightness(c Color) *Color {
	/*
		if c.Brightness > 1 {
			c.Brightness = 1
		} else if c.Brightness < 0 {
			c.Brightness = 0
		}

		hsl := toHSL(c)
		hsl.L *= c.Brightness
		return toRGB(hsl)
	*/
	if c.Brightness > 1 {
		c.Brightness = 1
	} else if c.Brightness < 0 {
		c.Brightness = 0
	}

	// Apply the brightness factor to each color component.
	newR := uint8(c.Red * c.Brightness)
	newG := uint8(c.Green * c.Brightness)
	newB := uint8(c.Blue * c.Brightness)

	return &Color{Red: float64(newR), Green: float64(newG), Blue: float64(newB)}
}

// ModifyBrightnessSlice will modify color brightness with given byte array
func ModifyBrightnessSlice(data []byte, factor float64) {
	for i := 0; i < len(data); i++ {
		v := int(float64(data[i]) * factor)
		if v > 255 {
			v = 255
		}
		data[i] = byte(v)
	}
}

// SetColor will generate byte output for RGB data
func SetColor(data map[int][]byte) []byte {
	buffer := make([]byte, len(data)*3)
	i := 0

	// We need to sort array due to the nature of RGB.
	// R G B needs to be applied in the same way it was created.
	keys := make([]int, 0)
	for k := range data {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	for _, k := range keys {
		buffer[i] = data[k][0]   // r
		buffer[i+1] = data[k][1] // g
		buffer[i+2] = data[k][2] // b
		i += 3                   // Move to the next place
	}

	return buffer
}

// SetColorInverted will generate byte output for RGB data in inverted state
func SetColorInverted(data map[int][]byte) []byte {
	buffer := make([]byte, len(data)*3)
	i := 0

	// We need to sort array due to the nature of RGB.
	// R G B needs to be applied in the same way it was created.
	keys := make([]int, 0)
	for k := range data {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	for _, k := range keys {
		buffer[i] = data[k][2]   // r
		buffer[i+1] = data[k][1] // g
		buffer[i+2] = data[k][0] // b
		i += 3                   // Move to the next place
	}

	return buffer
}

// GetBrightnessValue will return brightness value in float64 based on mode
func GetBrightnessValue(mode uint8) float64 {
	switch mode {
	case 1:
		return 0.3
	case 2:
		return 0.6
	case 3:
		return 1
	case 4:
		return 0
	}
	return 0
}

// GetBrightnessValueFloat will return brightness value in float64
func GetBrightnessValueFloat(mode uint8) float64 {
	return float64(mode) / 100
}
