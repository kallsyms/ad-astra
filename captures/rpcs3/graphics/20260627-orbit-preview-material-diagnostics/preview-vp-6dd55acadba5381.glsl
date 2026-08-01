#version 450

#extension GL_EXT_scalar_block_layout : require
#extension GL_EXT_uniform_buffer_unsized_array : require
#extension GL_ARB_separate_shader_objects : enable


// Small structures that should be defined before any backend logic
// Avoid arrays and sub-vec4 members because of std140 padding constraints
struct sampler_info
{
	float scale_x, scale_y, scale_z;  // 12
	float bias_x, bias_y, bias_z;     // 24
	float clamp_min_x, clamp_min_y;   // 32
	float clamp_max_x, clamp_max_y;   // 40
	uint remap;                       // 44
	uint flags;                       // 48
};

struct vertex_context_t
{
	mat4 scale_offset_mat;
	uint user_clip_configuration_bits;
	uint transform_branch_bits;
	float point_size;
	float z_near;
	float z_far;
	float reserved[3];
};

struct draw_parameters_t
{
	uint vertex_base_index;
	uint vertex_index_offset;
	uint draw_id;
	uint xform_constants_offset;
	uint vs_context_offset;
	uint fs_constants_offset;
	uint fs_context_offset;
	uint fs_texture_base_index;
	uint fs_stipple_pattern_offset;
	uint reserved;
	uvec2 attrib_data[16];
};

struct fragment_context_t
{
	float fog_param0;
	float fog_param1;
	uint rop_control;
	float alpha_ref;
	uint fog_mode;
	float wpos_scale;
	vec2 wpos_bias;
};

#define get_draw_params() draw_parameters[draw_parameters_offset]
#define vs_context_offset get_draw_params().vs_context_offset

#define get_vertex_context() vertex_contexts[vs_context_offset]
#define get_user_clip_config() get_vertex_context().user_clip_configuration_bits

layout(std430, set=0, binding=3) uniform VertexContextBuffer
{
	vertex_context_t vertex_contexts[];
};

layout(std430, set=0, binding=2) readonly restrict buffer DrawParametersBuffer
{
	draw_parameters_t draw_parameters[];
};

layout(push_constant) uniform push_constants_block
{
	uint draw_parameters_offset;
};

layout(set=0, binding=0) uniform usamplerBuffer persistent_input_stream;
layout(set=0, binding=1) uniform usamplerBuffer volatile_input_stream;

layout(location=10) out vec4 diff_color;
layout(location=12) out vec4 spec_color;
layout(location=11) out vec4 diff_color1;
layout(location=13) out vec4 spec_color1;
layout(location=14) out vec4 fog_c;
layout(location=0) out vec4 tc0;
layout(location=1) out vec4 tc1;
layout(location=2) out vec4 tc2;
layout(location=3) out vec4 tc3;
layout(location=4) out vec4 tc4;
layout(location=5) out vec4 tc5;
layout(location=6) out vec4 tc6;
layout(location=7) out vec4 tc7;
layout(location=8) out vec4 tc8;
layout(location=9) out vec4 tc9;
layout(location=15) out flat uvec4 draw_params_payload;

layout(std430, set=0, binding=4) uniform VertexConstantsBuffer
{
	vec4 vc[];
};


#define CLIP_PLANE_DISABLED 1
#define is_user_clip_enabled(idx) (_get_bits(get_user_clip_config(), idx * 2, 2) != CLIP_PLANE_DISABLED)
#define user_clip_factor(idx) (float(_get_bits(get_user_clip_config(), idx * 2, 2)) - 1.f)



#define _select mix
#define _saturate(x) clamp(x, 0., 1.)
#define _get_bits(x, off, count) bitfieldExtract(x, off, count)
#define _set_bits(x, y, off, count) bitfieldInsert(x, y, off, count)
#define _test_bit(x, y) (_get_bits(x, y, 1) != 0)
#define _rand(seed) fract(sin(dot(seed.xy, vec2(12.9898f, 78.233f))) * 43758.5453f)

#ifdef _GPU_LOW_PRECISION_COMPARE
#define CMP_FIXUP(a) (sign(a) * 16. + a)
#else
#define CMP_FIXUP(a) (a)
#endif

#ifdef _ENABLE_LIT_EMULATION
vec4 lit_legacy(const in vec4 val)
{
	vec4 clamped_val = vec4(max(val.xy, vec2(0.)), val.zw);
	return vec4(
		1.,
		clamped_val.x,
		exp2(clamped_val.w * log2(max(clamped_val.y, 0.0000000001))) * sign(clamped_val.x),
		1.);
}
#endif

#define _EMULATE_ZCLIP_XFORM_FALLBACK


#ifdef _FORCE_POSITION_INVARIANCE
// PS3 has shader invariance, but we don't really care about most attributes outside ATTR0
invariant gl_Position;
#endif

#ifdef _EMULATE_ZCLIP_XFORM_STANDARD
// Technically the depth value here is the 'final' depth that should be stored in the Z buffer.
// Forward mapping eqn is d' = d * (f - n) + n, where d' is the stored Z value (this) and d is the normalized API value.
vec4 apply_zclip_xform(
	const in vec4 pos,
	const in float near_plane,
	const in float far_plane)
{
	if (pos.w != 0.0)
	{
		const float real_n = min(far_plane, near_plane);
		const float real_f = max(far_plane, near_plane);
		const double depth_range = double(real_f - real_n);
		const double inv_range = (depth_range > 0.000001) ? (1.0 / (depth_range * pos.w)) : 0.0;
		const double actual_d = (double(pos.z) - double(real_n * pos.w)) * inv_range;
		const double nearest_d = floor(actual_d + 0.5);
		const double epsilon = (inv_range * pos.w) / 16777215.;     // Epsilon value is the minimum discernable change in Z that should affect the stored Z
		const double d = _select(actual_d, nearest_d, abs(actual_d - nearest_d) < epsilon);
		return vec4(pos.xy, float(d * pos.w), pos.w);
	}
	else
	{
		return pos; // Only values where Z=0 can ever pass this clip
	}
}
#elif defined(_EMULATE_ZCLIP_XFORM_FALLBACK)
vec4 apply_zclip_xform(
	const in vec4 pos,
	const in float near_plane,
	const in float far_plane)
{
	float d = float(pos.z / pos.w);
	if (d < 0.f && d >= near_plane)
	{
		// Clamp
		d = 0.f;
	}
	else if (d > 1.f && d <= far_plane)
	{
		// Compress Z and store towards highest end of the range
		d = min(1., 0.99 + (0.01 * (pos.z - near_plane) / (far_plane - near_plane)));
	}
	else // This catch-call also handles w=0 since d=inf
	{
		return pos;
	}

	return vec4(pos.x, pos.y, d * pos.w, pos.w);
}
#endif

#if defined(_ENABLE_INSTANCED_CONSTANTS)
// Workaround for GL vs VK builtin variable naming
#ifdef VULKAN
#define _gl_InstanceID gl_InstanceIndex
#else
#define _gl_InstanceID gl_InstanceID
#endif

vec4 _fetch_constant(const in int base_offset)
{
	// Get virtual draw/instance id. Normally will be 1:1 based on instance index
	const int indirection_offset = (_gl_InstanceID * CONSTANTS_ARRAY_LENGTH) + base_offset;
	const int corrected_offset = constants_addressing_lookup[indirection_offset];
	return instanced_constants_array[corrected_offset];
}

vec4 _fetch_constant(const in uint base_offset)
{
	// uint override
	return _fetch_constant(int(base_offset));
}
#elif defined(VULKAN)
#define _fetch_constant(x) vc[x + xform_constants_offset]
#else
#define _fetch_constant(x) vc[x]
#endif

#define VTX_FMT_SNORM16 1
#define VTX_FMT_FLOAT32 2
#define VTX_FMT_FLOAT16 3
#define VTX_FMT_UNORM8  4
#define VTX_FMT_SINT16  5
#define VTX_FMT_COMP32  6
#define VTX_FMT_UINT8   7


#ifdef _INTEL_GLSL
// For intel GPUs which cannot access vectors in indexed mode (driver bug? or glsl version too low?)
// Note: Tested on Mesa iris with HD 530 and compilant path works fine, may be a bug on Windows proprietary drivers
void mov(inout uvec4 vector, const in int index, const in uint scalar)
{
	switch(index)
	{
		case 0: vector.x = scalar; return;
		case 1: vector.y = scalar; return;
		case 2: vector.z = scalar; return;
		case 3: vector.w = scalar; return;
	}
}

uint ref(const in uvec4 vector, const in int index)
{
	switch(index)
	{
		case 0: return vector.x;
		case 1: return vector.y;
		case 2: return vector.z;
		case 3: return vector.w;
	}
}
#else
#define mov(v, i, s) v[i] = s
#define ref(v, i) v[i]
#endif

#ifdef VULKAN
#define _gl_VertexID gl_VertexIndex
#else
#define _gl_VertexID gl_VertexID
#endif

struct attribute_desc
{
	uint type;
	uint attribute_size;
	uint starting_offset;
	uint stride;
	uint frequency;
	bool swap_bytes;
	bool is_volatile;
	bool modulo;
};

uint gen_bits(const in uint x, const in uint y, const in uint z, const in uint w, const in bool swap)
{
	return (swap) ?
		_set_bits(_set_bits(_set_bits(w, z, 8, 8), y, 16, 8), x, 24, 8) :
		_set_bits(_set_bits(_set_bits(x, y, 8, 8), z, 16, 8), w, 24, 8);
}

uint gen_bits(const in uint x, const in uint y, const in bool swap)
{
	return (swap) ? _set_bits(y, x, 8, 8) : _set_bits(x, y, 8, 8);
}

// NOTE: (int(n) or int(n)) is broken on some NVIDIA and INTEL hardware when the sign bit is involved.
// See https://github.com/RPCS3/rpcs3/issues/8990
vec4 sext(const in ivec4 bits)
{
	// convert raw 16 bit values into signed 32-bit float4 counterpart
	bvec4 sign_check = lessThan(bits, ivec4(0x8000));
	return _select(bits - 65536, bits, sign_check);
}

float sext(const in int bits)
{
	return (bits < 0x8000) ? float(bits) : float(bits - 65536); 
}

vec4 fetch_attribute(const in attribute_desc desc, const in int vertex_id, usamplerBuffer input_stream)
{
	const int elem_size_table[] = { 0, 2, 4, 2, 1, 2, 4, 1 };
	const float scaling_table[] = { 1., 32767.5, 1., 1., 255., 1., 32767., 1. };
	const int elem_size = elem_size_table[desc.type];
	const vec4 scale = scaling_table[desc.type].xxxx;

	uvec4 tmp, result = uvec4(0u);
	vec4 ret;
	int n, i = int((vertex_id * desc.stride) + desc.starting_offset);

	for (n = 0; n < desc.attribute_size; n++)
	{
		tmp.x = texelFetch(input_stream, i++).x;
		if (elem_size == 2)
		{
			tmp.y = texelFetch(input_stream, i++).x;
			tmp.x = gen_bits(tmp.x, tmp.y, desc.swap_bytes);
		}
		else if (elem_size == 4)
		{
			tmp.y = texelFetch(input_stream, i++).x;
			tmp.z = texelFetch(input_stream, i++).x;
			tmp.w = texelFetch(input_stream, i++).x;
			tmp.x = gen_bits(tmp.x, tmp.y, tmp.z, tmp.w, desc.swap_bytes);
		}

		mov(result, n, tmp.x);
	}

	// Actual decoding step is done in vector space, outside the loop
	if (desc.type == VTX_FMT_SNORM16 || desc.type == VTX_FMT_SINT16)
	{
		ret = sext(ivec4(result));
		ret = fma(vec4(0.5), vec4(desc.type == VTX_FMT_SNORM16), ret);
	}
	else if (desc.type == VTX_FMT_FLOAT32)
	{
		ret = uintBitsToFloat(result);
	}
	else if (desc.type == VTX_FMT_FLOAT16)
	{
		tmp.x = _set_bits(result.x, result.y, 16, 16);
		tmp.y = _set_bits(result.z, result.w, 16, 16);
		ret.xy = unpackHalf2x16(tmp.x);
		ret.zw = unpackHalf2x16(tmp.y);
	}
	else if (elem_size == 1) // (desc.type == VTX_FMT_UINT8 || desc.type == VTX_FMT_UNORM8)
	{
		// Ignore bswap on single byte channels
		ret = vec4(result);
	}
	else // if (desc.type == VTX_FMT_COMP32)
	{
		result = uvec4(_get_bits(result.x, 0, 11),
			_get_bits(result.x, 11, 11),
			_get_bits(result.x, 22, 10),
			uint(scale.x));
		ret = sext(ivec4(result) << ivec4(5, 5, 6, 0));
	}

	if (desc.attribute_size < 4)
	{
		ret.w = scale.x;
	}

	return ret / scale; 
}

attribute_desc fetch_desc(const in int location)
{
	// Each descriptor is 64 bits wide
	// [0-8] attribute stride
	// [8-24] attribute divisor
	// [24-27] attribute type
	// [27-30] attribute size
	// [30-31] reserved
	// [32-60] starting offset
	// [60-61] swap bytes flag
	// [61-62] volatile flag
	// [62-63] modulo enable flag;

#ifdef VULKAN
	// Fetch parameters streamed separately from draw parameters
	uvec2 attrib = get_draw_params().attrib_data[location];
#else
	// Data is packed into a ubo
	const int block = (location >> 1);
	const int sub_block = (location & 1) << 1;
	uvec2 attrib = uvec2(
		ref(input_attributes_blob[block], sub_block + 0),
		ref(input_attributes_blob[block], sub_block + 1));
#endif

	attribute_desc result;
	result.stride = _get_bits(attrib.x, 0, 8);
	result.frequency = _get_bits(attrib.x, 8, 16);
	result.type = _get_bits(attrib.x, 24, 3);
	result.attribute_size = _get_bits(attrib.x, 27, 3);
	result.starting_offset = _get_bits(attrib.y, 0, 29);
	result.swap_bytes = _test_bit(attrib.y, 29);
	result.is_volatile = _test_bit(attrib.y, 30);
	result.modulo = _test_bit(attrib.y, 31);
	return result;
}

#ifdef VULKAN
#define vertex_index_offset get_draw_params().vertex_index_offset
#define vertex_base_index get_draw_params().vertex_base_index
#endif

vec4 read_location(const in int location)
{
	int vertex_id;
	attribute_desc desc = fetch_desc(location);

	if (desc.frequency == 0)
	{
		vertex_id = 0;
	}
	else if (desc.modulo)
	{
		// if a vertex modifier is active; vertex_base must be 0 and is ignored
		vertex_id = (_gl_VertexID + int(vertex_index_offset)) % int(desc.frequency);
	}
	else
	{
		vertex_id = (_gl_VertexID - int(vertex_base_index)) / int(desc.frequency); 
	}

	if (desc.is_volatile)
	{
		return fetch_attribute(desc, vertex_id, volatile_input_stream);
	}
	else
	{
		return fetch_attribute(desc, vertex_id, persistent_input_stream);
	}
}

void write_fs_payload()
{
	draw_params_payload.x = get_draw_params().fs_constants_offset;
	draw_params_payload.y = get_draw_params().fs_context_offset;
	draw_params_payload.z = get_draw_params().fs_texture_base_index;
	draw_params_payload.w = get_draw_params().fs_stipple_pattern_offset;
}

vec4 dst_reg10 = vec4(0.0f, 0.0f, 0.0f, 1.0f), dst_reg8 = vec4(0.0f, 0.0f, 0.0f, 1.0f), dst_reg11 = vec4(0.0f, 0.0f, 0.0f, 1.0f), dst_reg0 = vec4(0.0f, 0.0f, 0.0f, 1.0f), dst_reg7 = vec4(0.0f, 0.0f, 0.0f, 1.0f), dst_reg9 = vec4(0.0f, 0.0f, 0.0f, 1.0f);
#define scale_offset_mat get_vertex_context().scale_offset_mat
#define transform_branch_bits get_vertex_context().transform_branch_bits
#define point_size get_vertex_context().point_size
#define z_near get_vertex_context().z_near
#define z_far get_vertex_context().z_far

void vs_main()
{
	vec4 r1 = vec4(0.);
	vec4 r0 = vec4(0.);
	vec4 r3 = vec4(0.);
	vec4 r2 = vec4(0.);
	ivec4 a0 = ivec4(0.);
	vec4 in_pos= read_location(0);
	vec4 in_tc0= read_location(8);
	vec4 in_tc2= read_location(10);
	vec4 in_normal= read_location(2);
	vec4 in_tc6= read_location(14);

uint xform_constants_offset = get_draw_params().xform_constants_offset;

	r1.xyz = fma(in_pos.xyzx, _fetch_constant(21).wwww, _fetch_constant(21).xyzx).xyz;
	r0.z = fma(in_pos.wwww, _fetch_constant(467).xxxx, -_fetch_constant(467).yyyy).z;
	r0.xy = fma(in_tc0.xyxx, _fetch_constant(22).xyxx, _fetch_constant(22).zwzz).xy;
	a0.x = ivec4(floor(r0.zzzz)).x;
	r0.zw = (r0.xxxy * in_tc2.xxxy).zw;
	dst_reg10 = r0;
	r1.w = vec4(dot(vec4(r1.xyzx.xyz, 1.0), _fetch_constant(26 + a0.x))).w;
	r3.x = vec4(dot(vec4(r1.xyzx.xyz, 1.0), _fetch_constant(25 + a0.x))).x;
	r2.x = vec4(dot(vec4(r1.xyzx.xyz, 1.0), _fetch_constant(24 + a0.x))).x;
	r1.x = vec4(dot(_fetch_constant(24 + a0.x).xyzx.xyz, in_normal.xyzx.xyz)).x;
	r0.w = vec4(dot(in_normal.xyzx.xyz, _fetch_constant(26 + a0.x).xyzx.xyz)).w;
	r0.z = vec4(dot(_fetch_constant(26 + a0.x).xyzx.xyz, in_tc6.xyzx.xyz)).z;
	r0.y = vec4(dot(_fetch_constant(25 + a0.x).xyzx.xyz, in_tc6.xyzx.xyz)).y;
	r0.x = vec4(dot(_fetch_constant(24 + a0.x).xyzx.xyz, in_tc6.xyzx.xyz)).x;
	r1.z = vec4(dot(in_normal.xyzx.xyz, _fetch_constant(25 + a0.x).xyzx.xyz)).z;
	dst_reg8 = r0.xyzz;
	dst_reg11.x = r2.xxxx.x;
	dst_reg11.y = r2.y = r3.xxxx.y;
	dst_reg11.z = r2.z = r1.wwww.z;
	r1.y = r1.zzzz.y;
	r3.y = r1.zzzz.y;
	r1.z = r0.wwww.z;
	r3.z = r0.wwww.z;
	r3.x = r1.xxxx.x;
	dst_reg0.w = vec4(dot(vec4(r2.xyzx.xyz, 1.0), _fetch_constant(7))).w;
	dst_reg0.z = vec4(dot(vec4(r2.xyzx.xyz, 1.0), _fetch_constant(6))).z;
	dst_reg0.y = vec4(dot(vec4(r2.xyzx.xyz, 1.0), _fetch_constant(5))).y;
	dst_reg0.x = vec4(dot(vec4(r2.xyzx.xyz, 1.0), _fetch_constant(4))).x;
	r1.w = clamp(vec4(dot(vec4(r3.xyzx.xyz, 1.0), _fetch_constant(23))).w, 0.0, 1.0);
	r2.xyz = (r1.zxyz * r0.yzxy).xyz;
	r0.xyz = fma(r1.yzxy, r0.zxyz, -r2.xyzx).xyz;
	dst_reg7 = r1;
	dst_reg9.xyz = (in_tc6.wwww * r0.xyzx).xyz;

}

void main ()
{

	vs_main();

write_fs_payload();

	gl_Position = dst_reg0;
	diff_color = vec4(0., 0., 0., 1.);
	spec_color = vec4(0., 0., 0., 1.);
	diff_color1 = vec4(0., 0., 0., 1.);
	spec_color1 = vec4(0., 0., 0., 1.);
	fog_c = vec4(0., 0., 0., 1.);
	gl_PointSize = point_size;
	tc0 = dst_reg7;
	tc1 = dst_reg8;
	tc2 = dst_reg9;
	tc3 = dst_reg10;
	tc4 = dst_reg11;
	tc5 = vec4(0., 0., 0., 1.);
	tc6 = vec4(0., 0., 0., 1.);
	tc7 = vec4(0., 0., 0., 1.);
	tc8 = vec4(0., 0., 0., 1.);
	tc9 = vec4(0., 0., 0., 1.);
	gl_Position = gl_Position * scale_offset_mat;
	gl_Position = apply_zclip_xform(gl_Position, z_near, z_far);
}
