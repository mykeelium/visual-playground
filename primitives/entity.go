package primitives

import (
	"github.com/gopxl/pixel/v2"
	"golang.org/x/image/colornames"
)

type Float2 pixel.Vec

type WorldBounds struct {
	MinX float64
	MaxX float64
	MinY float64
	MaxY float64
}

type Entity struct {
	Pos        Float2
	Radius     float64
	Color      Float2
	Velocity   Float2
	Acceleration Float2
	Speed      float64
}

type SpatialGrid struct {
	CellSize int
	Buckets  map[[2]int][]*Entity
}

func NewCircleEntity(x, y, radius float64, speed float64, r, g, b float64) *Entity {
	return &Entity{
		Pos:        Float2{X: x, Y: y},
		Radius:     radius,
		Color:      Float2{X: r, Y: g, Z: b},
		Velocity:   Float2{X: 0, Y: 0},
		Acceleration: Float2{X: 0, Y: 0},
		Speed:      speed,
	}
}

func (e *Entity) Update(dt float64) {
	e.Velocity.X += e.Acceleration.X * dt
	e.Velocity.Y += e.Acceleration.Y * dt
	
	e.Pos.X += e.Velocity.X * dt
	e.Pos.Y += e.Velocity.Y * dt
	
	e.Speed = e.Velocity.Length()
}

func (e *Entity) ApplyGravity(gravity Float2) {
	e.Acceleration = gravity
}

func (e *Entity) HandleBoundaryCollisions(bounds WorldBounds, restitution, friction float64) {
	if e.Pos.X < bounds.MinX {
		e.Pos.X = bounds.MinX
		e.Velocity.X = -e.Velocity.X * restitution
		e.Velocity.Y *= friction
	} else if e.Pos.X > bounds.MaxX {
		e.Pos.X = bounds.MaxX
		e.Velocity.X = -e.Velocity.X * restitution
		e.Velocity.Y *= friction
	}
	
	if e.Pos.Y < bounds.MinY {
		e.Pos.Y = bounds.MinY
		e.Velocity.Y = -e.Velocity.Y * restitution
		e.Velocity.X *= friction
	} else if e.Pos.Y > bounds.MaxY {
		e.Pos.Y = bounds.MaxY
		e.Velocity.Y = -e.Velocity.Y * restitution
		e.Velocity.X *= friction
	}
}

func (e *Entity) UpdateColorBasedOnSpeed(maxSpeed float64) {
	normalizedSpeed := e.Speed / maxSpeed
	if normalizedSpeed > 1.0 {
		normalizedSpeed = 1.0
	}
	
	colorValue := 0.5 + normalizedSpeed * 0.5
	e.Color = Float2{X: colorValue, Y: colorValue, Z: 1.0}
}

func (e *Entity) UpdateColorBasedOnRainbow() {
	rainbowColors := []float64{
		1.0, 0.0, 0.0, // red
		1.0, 0.5, 0.0, // orange
		1.0, 1.0, 0.0, // yellow
		0.0, 1.0, 0.0, // green
		0.0, 1.0, 1.0, // cyan
		0.0, 0.0, 1.0, // blue
		1.0, 0.0, 1.0, // magenta
	}
	
	index := int(e.Speed * 0.01) % len(rainbowColors)
	e.Color = Float2{
		X: rainbowColors[(index*3)+0],
		Y: rainbowColors[(index*3)+1],
		Z: rainbowColors[(index*3)+2],
	}
}

func (e *Entity) HandleObjectCollisions(grid *SpatialGrid) {
	cellX := int(e.Pos.X / float64(grid.CellSize))
	cellY := int(e.Pos.Y / float64(grid.CellSize))
	
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			bucket := grid.Buckets[[2]int{cellX + dx, cellY + dy}]
			for _, other := range bucket {
				if other == e {
					continue
				}
				
				dx := other.Pos.X - e.Pos.X
				dy := other.Pos.Y - e.Pos.Y
				distSq := dx*dx + dy*dy
				minDist := e.Radius + other.Radius
				
				if distSq < minDist*minDist {
					dist := pixel.V(float32(distSq)).Len()
					
					normalX := dx / dist
					normalY := dy / dist
					
					penetration := minDist - dist
					
					totalMass := e.Radius + other.Radius
					eMassRatio := other.Radius / totalMass
					otherMassRatio := e.Radius / totalMass
					
					e.Velocity.X += eMassRatio * penetration * normalX
					e.Velocity.Y += eMassRatio * penetration * normalY
					
					other.Velocity.X -= otherMassRatio * penetration * normalX
					other.Velocity.Y -= otherMassRatio * penetration * normalY
				}
			}
		}
	}
}

func (e *Entity) Draw(imd *imdraw.IMDraw) {
	imd.Color = pixel.RGB(e.Color.X, e.Color.Y, e.Color.Z)
	imd.Push(pixel.V(float32(e.Pos.X), float32(e.Pos.Y)))
	imd.Circle(e.Radius, 0)
}

func ApplyCircularForce(positive bool, entities []*Entity, mouse pixel.Vec, radius, strength float64, dt float64) {
	for _, e := range entities {
		dx := e.Pos.X - mouse.X
		dy := e.Pos.Y - mouse.Y
		distSq := dx*dx + dy*dy
		
		if distSq <= radius*radius {
			dist := pixel.V(float32(distSq)).Len()
			
			normalX := dx / dist
			normalY := dy / dist
			
			force := strength * dt
			
			if positive {
				e.Velocity.X += normalX * force
				e.Velocity.Y += normalY * force
			} else {
				e.Velocity.X -= normalX * force
				e.Velocity.Y -= normalY * force
			}
		}
	}
}

func (grid *SpatialGrid) Clear() {
	for k := range grid.Buckets {
		delete(grid.Buckets, k)
	}
}

func (grid *SpatialGrid) Insert(entity *Entity) {
	cellX := int(entity.Pos.X / float64(grid.CellSize))
	cellY := int(entity.Pos.Y / float64(grid.CellSize))
	
	key := [2]int{cellX, cellY}
	
	if _, exists := grid.Buckets[key]; !exists {
		grid.Buckets[key] = []*Entity{}
	}
	
	grid.Buckets[key] = append(grid.Buckets[key], entity)
}
