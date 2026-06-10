package main

import (
	"fmt"
	"log"
	"math"
	"runtime"
	"strings"
	"unsafe"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/mykeelium/visual-playground/primitives"
)

func init() {
	runtime.LockOSThread()
}

type Float2 struct {
	X, Y float32
}

const vertexShaderSrc = `
#version 330 core

layout(location = 0) in vec2 aCorner;     // quad corner: x,y in [-1,1]
layout(location = 1) in vec2 iP0;         // segment start in pixels
layout(location = 2) in vec2 iP1;         // segment end in pixels
layout(location = 3) in float iThickness; // thickness in pixels

uniform vec2 uViewport; // (width,height) in pixels

void main() {
    float t = (aCorner.x * 0.5) + 0.5;
    vec2 p = mix(iP0, iP1, t);

    vec2 d = iP1 - iP0;
    float len = length(d);
    vec2 dir = (len > 0.00001) ? (d / len) : vec2(1.0, 0.0);
    vec2 n = vec2(-dir.y, dir.x);

    float halfThick = iThickness * 0.5;
    vec2 world = p + n * (aCorner.y * halfThick);

    vec2 ndc = (world / uViewport) * 2.0 - 1.0;
    ndc.y = -ndc.y; // flip Y so +Y is up in world coords

    gl_Position = vec4(ndc, 0.0, 1.0);
}
` + "\x00"

const fragmentShaderSrc = `
#version 330 core
out vec4 FragColor;
uniform vec4 uColor;
void main() {
    FragColor = uColor;
}
` + "\x00"

func main() {
	if err := glfw.Init(); err != nil {
		log.Fatalf("glfw.Init: %v", err)
	}
	defer glfw.Terminate()

	// Request OpenGL 3.3 core profile.
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 3)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)

	w, h := 1280, 720
	win, err := glfw.CreateWindow(w, h, "Segment-Quad Instancing (OpenGL)", nil, nil)
	if err != nil {
		log.Fatalf("CreateWindow: %v", err)
	}
	win.MakeContextCurrent()
	glfw.SwapInterval(1)

	if err := gl.Init(); err != nil {
		log.Fatalf("gl.Init: %v", err)
	}

	fmt.Println("OpenGL:", gl.GoStr(gl.GetString(gl.VERSION)))
	fmt.Println("GLSL:", gl.GoStr(gl.GetString(gl.SHADING_LANGUAGE_VERSION)))

	// ---- Compile program (hardcoded pipeline) ----
	prog, err := newProgram(vertexShaderSrc, fragmentShaderSrc)
	if err != nil {
		log.Fatalf("shader program: %v", err)
	}
	gl.UseProgram(prog)

	uViewportLoc := gl.GetUniformLocation(prog, gl.Str("uViewport\x00"))
	uColorLoc := gl.GetUniformLocation(prog, gl.Str("uColor\x00"))

	// ---- Create buffers + VAO ----
	vao, quadVBO, quadEBO, instVBO := createSegmentQuadVAO()

	// Render state
	gl.Disable(gl.DEPTH_TEST)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)

	start := glfw.GetTime()

	for !win.ShouldClose() {
		glfw.PollEvents()

		fbw, fbh := win.GetFramebufferSize()
		gl.Viewport(0, 0, int32(fbw), int32(fbh))

		gl.ClearColor(0.05, 0.05, 0.07, 1.0)
		gl.Clear(gl.COLOR_BUFFER_BIT)

		t := glfw.GetTime() - start

		// Generate a polyline in pixel coordinates.
		verts := makeLissajousPolyline(float32(t), fbw, fbh, 2000)

		// Convert to instanced segments.
		instances := buildSegmentInstances(verts, 2.5) // thickness in pixels
		if len(instances) > 0 {
			// Upload instance buffer (dynamic).
			gl.BindBuffer(gl.ARRAY_BUFFER, instVBO)
			gl.BufferData(gl.ARRAY_BUFFER, len(instances)*int(unsafe.Sizeof(instances[0])), gl.Ptr(instances), gl.DYNAMIC_DRAW)

			gl.UseProgram(prog)
			gl.Uniform2f(uViewportLoc, float32(fbw), float32(fbh))
			gl.Uniform4f(uColorLoc, 0.9, 0.95, 1.0, 1.0)

			gl.BindVertexArray(vao)
			gl.DrawElementsInstanced(gl.TRIANGLES, 6, gl.UNSIGNED_INT, unsafe.Pointer(uintptr(0)), int32(len(instances)))
		}

		win.SwapBuffers()
	}

	// Cleanup
	gl.DeleteVertexArrays(1, &vao)
	gl.DeleteBuffers(1, &quadVBO)
	gl.DeleteBuffers(1, &quadEBO)
	gl.DeleteBuffers(1, &instVBO)
	gl.DeleteProgram(prog)
}

func makeLissajousPolyline(t float32, w, h int, n int) []Float2 {
	cx, cy := float32(w)/2, float32(h)/2
	rx := float32(w) * 0.40
	ry := float32(h) * 0.40

	fx := float32(3.0)
	fy := float32(2.0)
	phase := t * 0.7

	out := make([]Float2, 0, n)
	for i := 0; i < n; i++ {
		u := float32(i) / float32(n-1) // 0..1
		a := u * 2 * math.Pi

		x := cx + rx*float32(math.Sin(float64(fx*a+phase)))
		y := cy + ry*float32(math.Sin(float64(fy*a)))
		out = append(out, Float2{X: x, Y: y})
	}
	return out
}

func buildSegmentInstances(verts []Float2, thickness float32) []primitives.SegmentInstance {
	if len(verts) < 2 {
		return nil
	}
	instances := make([]primitives.SegmentInstance, 0, len(verts)-1)
	for i := 0; i < len(verts)-1; i++ {
		p0 := verts[i]
		p1 := verts[i+1]
		instances = append(instances, primitives.SegmentInstance{
			P0x: p0.X, P0y: p0.Y,
			P1x: p1.X, P1y: p1.Y,
			Thickness: thickness,
		})
	}
	return instances
}

func createSegmentQuadVAO() (vao, quadVBO, quadEBO, instVBO uint32) {
	// Unit quad corners in [-1,1] space.
	quadCorners := []float32{
		-1, -1,
		+1, -1,
		+1, +1,
		-1, +1,
	}
	indices := []uint32{0, 1, 2, 2, 3, 0}

	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)

	// Quad VBO
	gl.GenBuffers(1, &quadVBO)
	gl.BindBuffer(gl.ARRAY_BUFFER, quadVBO)
	gl.BufferData(gl.ARRAY_BUFFER, len(quadCorners)*4, gl.Ptr(quadCorners), gl.STATIC_DRAW)

	// Quad EBO
	gl.GenBuffers(1, &quadEBO)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, quadEBO)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(indices)*4, gl.Ptr(indices), gl.STATIC_DRAW)

	// Attribute 0: aCorner (vec2), per-vertex
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointer(0, 2, gl.FLOAT, false, 2*4, unsafe.Pointer(uintptr(0)))

	// Instance VBO (empty initially)
	gl.GenBuffers(1, &instVBO)
	gl.BindBuffer(gl.ARRAY_BUFFER, instVBO)
	gl.BufferData(gl.ARRAY_BUFFER, 0, nil, gl.DYNAMIC_DRAW)

	stride := int32(unsafe.Sizeof(primitives.SegmentInstance{}))

	// Attribute 1: iP0 (vec2) at offset 0, per-instance
	gl.EnableVertexAttribArray(1)
	gl.VertexAttribPointer(1, 2, gl.FLOAT, false, stride, unsafe.Pointer(uintptr(0)))
	gl.VertexAttribDivisor(1, 1)

	// Attribute 2: iP1 (vec2) at offset 8, per-instance
	gl.EnableVertexAttribArray(2)
	gl.VertexAttribPointer(2, 2, gl.FLOAT, false, stride, unsafe.Pointer(uintptr(8)))
	gl.VertexAttribDivisor(2, 1)

	// Attribute 3: iThickness (float) at offset 16, per-instance
	gl.EnableVertexAttribArray(3)
	gl.VertexAttribPointer(3, 1, gl.FLOAT, false, stride, unsafe.Pointer(uintptr(16)))
	gl.VertexAttribDivisor(3, 1)

	gl.BindVertexArray(0)
	return
}

func newProgram(vsSrc, fsSrc string) (uint32, error) {
	vs, err := compileShader(vsSrc, gl.VERTEX_SHADER)
	if err != nil {
		return 0, err
	}
	fs, err := compileShader(fsSrc, gl.FRAGMENT_SHADER)
	if err != nil {
		gl.DeleteShader(vs)
		return 0, err
	}

	prog := gl.CreateProgram()
	gl.AttachShader(prog, vs)
	gl.AttachShader(prog, fs)
	gl.LinkProgram(prog)

	// Shaders can be deleted after linking.
	gl.DeleteShader(vs)
	gl.DeleteShader(fs)

	var status int32
	gl.GetProgramiv(prog, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		var logLen int32
		gl.GetProgramiv(prog, gl.INFO_LOG_LENGTH, &logLen)
		msg := strings.Repeat("\x00", int(logLen+1))
		gl.GetProgramInfoLog(prog, logLen, nil, gl.Str(msg))
		gl.DeleteProgram(prog)
		return 0, fmt.Errorf("program link failed: %s", msg)
	}

	return prog, nil
}

func compileShader(src string, shaderType uint32) (uint32, error) {
	sh := gl.CreateShader(shaderType)
	csources, free := gl.Strs(src)
	gl.ShaderSource(sh, 1, csources, nil)
	free()
	gl.CompileShader(sh)

	var status int32
	gl.GetShaderiv(sh, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		var logLen int32
		gl.GetShaderiv(sh, gl.INFO_LOG_LENGTH, &logLen)
		msg := strings.Repeat("\x00", int(logLen+1))
		gl.GetShaderInfoLog(sh, logLen, nil, gl.Str(msg))
		gl.DeleteShader(sh)
		return 0, fmt.Errorf("shader compile failed: %s", msg)
	}
	return sh, nil
}
