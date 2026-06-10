// Package views handles some fo the logic pertaining to screens, as well as controls
package views

import (
	"image/color"
	"time"

	"github.com/gopxl/pixel/v2/backends/opengl"
	"github.com/mykeelium/visual-playground/sources"
)

type Screen interface {
	Window() *opengl.Window
	DT() float64
	Clear()
	Present()
}

type Plotter interface {
	PlotXY(screen Screen, pts []sources.XY, intensity float64)
	PlotTime(screen Screen, vs []float64, intensity float64)
}

type PixelScreen struct {
	win        *opengl.Window
	lastT      time.Time
	dt         float64
	canvas     *opengl.Canvas
	currentMesh MeshID
	meshRegistry *MeshRegistry
	msgChan    chan any
	buttonRect image.Rectangle
}

func NewPixelScreen(cfg opengl.WindowConfig) *PixelScreen {
	win, _ := opengl.NewWindow(cfg)
	return &PixelScreen{
		win:   win,
		lastT: time.Now(),
	}
}

func (s *PixelScreen) SetCanvas(canvas *opengl.Canvas) {
	s.canvas = canvas
}

func (s *PixelScreen) Window() *opengl.Window { return s.win }

func (s *PixelScreen) DT() float64 {
	now := time.Now()
	s.dt = now.Sub(s.lastT).Seconds()
	s.lastT = now
	return s.dt
}

func (s *PixelScreen) SetMeshMode(id MeshID, mode DrawMode) {
	if mesh, exists := s.meshRegistry.meshes[id]; exists {
		mesh.Mode = mode
		s.meshRegistry.meshes[id] = mesh
		// Notify state machine of change
		s.msgChan <- struct{}{}
		// Update button position and appearance
		s.buttonRect = image.Rect(10, 10, 150, 40)
		s.buttonColor = color.RGBA{0x80, 0x80, 0x80, 0xff} // Gray
		// Add hover effect
		s.buttonHover = false
	}
}

func (s *PixelScreen) Clear()   { s.win.Clear(color.Black) }
func (s *PixelScreen) Present() { s.win.Update() }
