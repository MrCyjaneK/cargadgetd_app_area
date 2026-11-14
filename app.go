package main

import (
	"image"
	"image/color"
	"log"
	"sync"
	"time"
)

// loc is one broadcast fix. The area card only needs a position and a speed.
type loc struct {
	HasPos   bool
	Lat, Lon float64
	HasSpeed bool
	Kmh      int
}

type snap interface {
	Snapshot() loc
	Close()
}

const (
	attnFullscreen = 0
	attnOverlay    = 1
	attnRelease    = -1
	overlayOnlyMsg = "This app is overlay only"
)

// Shell is the entering-card app. The type name matches the drive code that
// used to live in the neon shell.
type Shell struct {
	mu      sync.Mutex
	uiReady bool
	uiScale float32
	logOn   bool
	gpsSrc  snap
	hosted  bool
	fix     loc

	place        string
	cityLat      float64
	cityLon      float64
	cityQueried  bool
	cityBusy     bool
	cityAnswered bool
	cityHits     []placeHit
	cityFailed   time.Time
	speedHist    []speedSample
	speedKmh     float64
	areaName     string
	areaAt       time.Time
	attn         func(int)
	shown        bool
}

func NewShell() *Shell {
	return &Shell{uiReady: true, uiScale: 1}
}

func (s *Shell) logf(format string, args ...any) {
	log.Printf("area: "+format, args...)
}

func (s *Shell) GPSFix(hasPos bool, lat, lon float64, hasSpeed bool, kmh int) {
	s.mu.Lock()
	s.hosted = true
	s.fix = loc{HasPos: hasPos, Lat: lat, Lon: lon, HasSpeed: hasSpeed, Kmh: kmh}
	f := s.fix
	s.mu.Unlock()
	now := time.Now()
	s.noteCity(now, f)
	s.applyCity(now)
}

func (s *Shell) raise() {
	s.mu.Lock()
	s.shown = true
	fn := s.attn
	s.mu.Unlock()
	if fn != nil {
		fn(attnOverlay)
	}
}

func (s *Shell) release() {
	s.mu.Lock()
	if !s.shown {
		s.mu.Unlock()
		return
	}
	s.shown = false
	fn := s.attn
	s.mu.Unlock()
	if fn != nil {
		fn(attnRelease)
	}
}

func (s *Shell) Draw(dst *image.RGBA, now time.Time) {
	s.paint(dst, now, attnOverlay)
}

func (s *Shell) paint(dst *image.RGBA, now time.Time, context int) {
	s.mu.Lock()
	hosted := s.hosted
	f := s.fix
	src := s.gpsSrc
	s.uiReady = true
	if dst != nil && dst.Bounds().Dy() > 0 {
		s.uiScale = float32(dst.Bounds().Dy()) / 480
		if s.uiScale < 0.25 {
			s.uiScale = 0.25
		}
	}
	s.mu.Unlock()
	if !hosted && src != nil {
		f = src.Snapshot()
	}
	s.noteCity(now, f)
	s.applyCity(now)
	if dst == nil {
		return
	}
	if context == attnFullscreen {
		paintOverlayOnly(dst)
		return
	}
	for i := range dst.Pix {
		dst.Pix[i] = 0
	}
	if !areaEnabled() {
		s.release()
		return
	}
	s.paintArea(dst, now)
	if s.cardDone(now) {
		s.release()
	}
}

func (s *Shell) cardDone(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.areaName == "" || s.areaAt.IsZero() {
		return false
	}
	return now.Sub(s.areaAt) >= areaHold
}

func paintOverlayOnly(dst *image.RGBA) {
	b := dst.Bounds()
	fillRect(dst, b, color.NRGBA{R: 16, G: 20, B: 24, A: 255})
	scale := 1
	if b.Dy() >= 160 {
		scale = 2
	}
	drawString(dst, overlayOnlyMsg, (b.Min.X+b.Max.X)/2, (b.Min.Y+b.Max.Y)/2, scale, colFG, true)
}

var areaApp = NewShell()
