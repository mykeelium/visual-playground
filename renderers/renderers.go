package renderers

type RenderContext struct {
	Frame *Frame
}

func (rc *RenderContext) Draw(key DrawKey, inst Instance) {
	b := rc.Frame.Batches[key]
	if b == nil {
		b = &Batch{Key: key}
		rc.Frame.Batches[key] = b
	}
	b.Instances = append(b.Instances, inst)
}

type FrameContext struct {
	Time   float64
	Delta  float64
	Width  int
	Height int
}
