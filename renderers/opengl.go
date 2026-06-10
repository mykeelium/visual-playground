package renderers

import (
	"github.com/mykeelium/visual-playground/meshes"
	"github.com/mykeelium/visual-playground/primitives"
)

type Mesh struct {
	VertexBuffer Buffer
	IndexBuffer  Buffer
	IndexCount   int
	VertexLayout VertexLayout
}

type MeshDesc struct {
	Vertices  []byte
	Indices   []byte
	IndexType IndexType
	Layout    VertexLayout
	Usage     BufferUsage
}

type PrimitiveType string

var PrimitiveTypePoint = "point"
var PrimitiveTypeTriangle = "triangle"

type DrawBatch struct {
	Mesh      meshes.MeshID
	Instances []primitives.SegmentInstance
}

type GPUMesh struct {
	VertexBuffer primitives.Buffer
	IndexBuffer  primitives.Buffer
	IndexCount   int
	Primitive    PrimitiveType
}

type GLBackend struct {
	meshes *meshes.MeshRegistry

	gpuMeshes map[meshes.MeshID]*GPUMesh

	program uint32
	vao     uint32

	quadVBO uint32
	quadEBO uint32
	instVBO uint32
}

type DrawKey struct {
	Pipeline Pipeline
	Mesh     Mesh
}

type Batch struct {
	Key       DrawKey
	Instances []Instance
}

type Frame struct {
	Batches map[DrawKey]*Batch
}

type Cmd interface {
	BeginPass(pass PassDesc)
	EndPass()

	BindPipeline(p Pipeline)
	BindVertextBufer(slot int, buf Buffer, offset int)
	BindIndexBuffer(buf Buffer, indexType IndexType, offset int)

	DrawIndexed(indexCount, instanceCount, firstIndex, vertexOffset, firstInstance int)
	PushConstants(stage ShaderStage, data []byte)
}

type Backend interface {
	Init(cfg BackendConfig) error
	Shutdown()

	// Frame Lifecycle
	BeginFrame(fc *FrameContext) (cmd Cmd, err error)
	EndFrame(fc *FrameContext) error

	// Resource Management
	CreateBuffer(desc BufferDesc) (Buffer, error)
	UpdateBuffer(buf Buffer, data []byte, offset int) error
	DestroyBuffer(buf Buffer)

	CreatePipeline(desc PipelineDesc) (Pipeline, error)
	DestroyPipeline(p Pipeline)

	CreateMesh(desc MeshDesc) (Mesh, error)
	DestroyMesh(m Mesh)
}
