#version 460
#extension GL_EXT_buffer_reference : require
#extension GL_EXT_scalar_block_layout : require

// Vertex matches vertex in main.go: a position in clip space and a linear
// color. The scalar layout packs it into 20 bytes, as Go does.
struct Vertex {
    vec2 position;
    vec3 color;
};

// Vertices is the vertex buffer, reached through its device address.
layout(buffer_reference, scalar) readonly buffer Vertices {
    Vertex vertices[];
};

// Root is the draw's root data: the address of the vertex buffer.
layout(push_constant) uniform Root {
    Vertices vertexBuffer;
} root;

layout(location = 0) out vec3 color;

void main() {
    Vertex vertex = root.vertexBuffer.vertices[gl_VertexIndex];
    gl_Position = vec4(vertex.position, 0.0, 1.0);
    color = vertex.color;
}
