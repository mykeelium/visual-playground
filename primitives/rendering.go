package primitives

type Vertex struct {
	Pos [2]float32
}

type Instance struct {
	M0    [4]float32
	M1    [4]float32
	M2    [4]float32
	M3    [4]float32
	Color [4]float32
}

type SegmentInstance struct {
	P0x, P0y  float32
	P1x, P1y  float32
	Thickness float32
	_pad      float32 // padding
}
