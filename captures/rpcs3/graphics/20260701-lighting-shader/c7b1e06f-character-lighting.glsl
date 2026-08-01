#version 450
#extension GL_EXT_scalar_block_layout: require
#extension GL_EXT_uniform_buffer_unsized_array: require
#extension GL_ARB_separate_shader_objects: enable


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


layout(set=1, binding=4) uniform sampler2D tex3;
layout(set=1, binding=5) uniform sampler2D tex0;
layout(set=1, binding=6) uniform sampler2D tex6;
layout(set=1, binding=7) uniform sampler2D tex5;
layout(set=1, binding=8) uniform sampler2D tex1;
layout(set=1, binding=9) uniform sampler2D tex4;
layout(set=1, binding=10) uniform sampler2D tex2;
layout(location=15) in flat uvec4 draw_params_payload;

#define _fs_constants_offset draw_params_payload.x
#define _fs_context_offset draw_params_payload.y
#define _fs_texture_base_index draw_params_payload.z
#define _fs_stipple_pattern_array_offset draw_params_payload.w

layout(std430, set=1, binding=1) uniform FragmentConstantsBuffer
{
	vec4 fc[];
};
#define _fetch_constant(x) fc[x + _fs_constants_offset]

layout(std430, set=1, binding=0) uniform FragmentStateBuffer
{
	fragment_context_t fs_contexts[];
};

layout(std430, set=1, binding=2) uniform TextureParametersBuffer
{
	sampler_info texture_parameters[];
};

layout(std430, set=1, binding=3) readonly buffer RasterizerHeap
{
	uvec4 stipple_pattern[];
};


layout(location=0) in vec4 tc0;
layout(location=1) in vec4 tc1;
layout(location=2) in vec4 tc2;


layout(location=0) out vec4 ocol0;
vec4 ocol1; // Unused
vec4 ocol2; // Unused
vec4 ocol3; // Unused

#define texture_base_index _fs_texture_base_index
#define TEX_PARAM(index) texture_parameters_##index

// ROP control
#define ALPHA_TEST_ENABLE_BIT        0
#define SRGB_FRAMEBUFFER_BIT         1
#define ALPHA_TO_COVERAGE_ENABLE_BIT 2
#define MSAA_WRITE_ENABLE_BIT        17
#define INT_FRAMEBUFFER_BIT          16
#define POLYGON_STIPPLE_ENABLE_BIT   3
#define ALPHA_TEST_FUNC_OFFSET       18
#define ALPHA_TEST_FUNC_LENGTH       3
#define MSAA_SAMPLE_CTRL_OFFSET      21
#define MSAA_SAMPLE_CTRL_LENGTH      2
#define ROP_CMD_MASK                 15

#define col0 h0
#define col1 h4
#define col2 h6
#define col3 h8

#define _32_BIT_OUTPUT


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

#define _ENABLE_SRGB_TO_LINEAR



#ifdef _32_BIT_OUTPUT
// Everything is fp32 on ouput channels
#define _mrt_color_t(expr) expr
#else
// Mixed types. We have fp16 outputs
#define _mrt_color_t f16vec4
#endif

#if defined(_ENABLE_ROP_OUTPUT_ROUNDING) || defined(_ENABLE_PROGRAMMABLE_BLENDING)
// Truncate float by discarding lower 12-bits of the mantissa
#define _fx12_truncate(x) uintBitsToFloat(floatBitsToUint(x) & 0xfffff000u)

// Default. Used when we're not utilizing native fp16
vec4 round_to_8bit(const in vec4 v4)
{
	uvec4 raw = uvec4(floor(fma(_fx12_truncate(v4), vec4(255.), vec4(0.5))));
	return vec4(raw) / vec4(255.);
}
#ifndef _32_BIT_OUTPUT
f16vec4 round_to_8bit(const in f16vec4 v4)
{
	uvec4 raw = uvec4(floor(fma(_fx12_truncate(vec4(v4)), f16vec4(255.), f16vec4(0.5))));
	return f16vec4(raw) / f16vec4(255.);
}
#endif
#endif

#ifdef _DISABLE_EARLY_DISCARD
bool _fragment_discard = false;
#define _kill() _fragment_discard = true
#else
#define _kill() discard
#endif

#ifdef _ENABLE_WPOS
vec4 get_wpos()
{
	float abs_scale = abs(wpos_scale);
	return (gl_FragCoord * vec4(abs_scale, wpos_scale, 1., 1.)) + vec4(wpos_bias, 0., 0.);
}
#endif

#ifdef _ENABLE_FOG_READ
vec4 fetch_fog_value(const in uint mode)
{
	vec4 result = vec4(fog_c.x, 0., 0., 0.);
	switch(mode)
	{
	default:
		return result;
	case FOG_LINEAR:
		// linear
		result.y = fog_param1 * fog_c.x + (fog_param0 - 1.);
		break;
	case FOG_EXP:
		// exponential
		result.y = exp(11.084 * (fog_param1 * fog_c.x + fog_param0 - 1.5));
		break;
	case FOG_EXP2:
		// exponential2
		result.y = exp(-pow(4.709 * (fog_param1 * fog_c.x + fog_param0 - 1.5), 2.));
		break;
	case FOG_EXP_ABS:
		// exponential_abs
		result.y = exp(11.084 * (fog_param1 * abs(fog_c.x) + fog_param0 - 1.5));
		break;
	case FOG_EXP2_ABS:
		// exponential2_abs
		result.y = exp(-pow(4.709 * (fog_param1 * abs(fog_c.x) + fog_param0 - 1.5), 2.));
		break;
	case FOG_LINEAR_ABS:
		// linear_abs
		result.y = fog_param1 * abs(fog_c.x) + (fog_param0 - 1.);
		break;
	}

	result.y = clamp(result.y, 0., 1.);
	return result;
}
#endif

#ifdef _ENABLE_ALPHA_TO_COVERAGE_TEST
// Purely stochastic
bool coverage_test_passes(const in vec4 _sample)
{
	float random_val = _rand(gl_FragCoord);
	return (_sample.a > random_val);
}
#endif

#ifdef _ENABLE_LINEAR_TO_SRGB
vec4 linear_to_srgb(const in vec4 cl)
{
	vec4 low = cl * 12.92;
	vec4 high = 1.055 * pow(cl, vec4(1. / 2.4)) - 0.055;
	bvec4 selection = lessThan(cl, vec4(0.0031308));
	return clamp(mix(high, low, selection), 0., 1.);
}
#endif

#ifdef _ENABLE_SRGB_TO_LINEAR
vec4 srgb_to_linear(const in vec4 cs)
{
	vec4 a = cs / 12.92;
	vec4 b = pow((cs + 0.055) / 1.055, vec4(2.4));
	return _select(a, b, greaterThan(cs, vec4(0.04045)));
}
#endif

#ifdef _ENABLE_COMPARISON_FUNC
// Required by all fragment shaders for alpha test
bool comparison_passes(const in float a, const in float b, const in uint func)
{
	switch (func)
	{
		default:
		case 0: return false; //never
		case 1: return (CMP_FIXUP(a) < CMP_FIXUP(b)); //less
		case 2: return (CMP_FIXUP(a) == CMP_FIXUP(b)); //equal
		case 3: return (CMP_FIXUP(a) <= CMP_FIXUP(b)); //lequal
		case 4: return (CMP_FIXUP(a) > CMP_FIXUP(b)); //greater
		case 5: return (CMP_FIXUP(a) != CMP_FIXUP(b)); //nequal
		case 6: return (CMP_FIXUP(a) >= CMP_FIXUP(b)); //gequal
		case 7: return true; //always
	}
}
#endif

#define GAMMA_R_BIT  1
#define GAMMA_G_BIT  2
#define GAMMA_B_BIT  3
#define GAMMA_A_BIT  0
#define EXPAND_R_BIT 7
#define EXPAND_G_BIT 8
#define EXPAND_B_BIT 9
#define EXPAND_A_BIT 6
#define SEXT_R_BIT 11
#define SEXT_G_BIT 12
#define SEXT_B_BIT 13
#define SEXT_A_BIT 10
#define WRAP_S_BIT 22
#define WRAP_T_BIT 23
#define WRAP_R_BIT 24
#define ALPHAKILL     4
#define RENORMALIZE   5
#define DEPTH_FLOAT   14
#define DEPTH_COMPARE 15
#define FILTERED_MAG_BIT 18
#define FILTERED_MIN_BIT 19
#define INT_COORDS_BIT   20
#define CLAMP_COORDS_BIT 21
#define FORMAT_FEATURE_SIGNED_BIT 25
#define FORMAT_FEATURE_GAMMA_BIT 27
#define FORMAT_FEATURE_BIASED_RENORMALIZATION_BIT 26
#define FORMAT_FEATURE_16BIT_CHANNELS_BIT 28

#define _EMULATED_TEXSHADOW
#define _ENABLE_TEX2D
#define _ENABLE_FORMAT_CONVERSION


#define GAMMA_R_MASK  (1 << GAMMA_R_BIT)
#define GAMMA_G_MASK  (1 << GAMMA_G_BIT)
#define GAMMA_B_MASK  (1 << GAMMA_B_BIT)
#define GAMMA_A_MASK  (1 << GAMMA_A_BIT)
#define EXPAND_R_MASK (1 << EXPAND_R_BIT)
#define EXPAND_G_MASK (1 << EXPAND_G_BIT)
#define EXPAND_B_MASK (1 << EXPAND_B_BIT)
#define EXPAND_A_MASK (1 << EXPAND_A_BIT)
#define SEXT_R_MASK   (1 << SEXT_R_BIT)
#define SEXT_G_MASK   (1 << SEXT_G_BIT)
#define SEXT_B_MASK   (1 << SEXT_B_BIT)
#define SEXT_A_MASK   (1 << SEXT_A_BIT)
#define WRAP_S_MASK   (1 << WRAP_S_BIT)
#define WRAP_T_MASK   (1 << WRAP_T_BIT)
#define WRAP_R_MASK   (1 << WRAP_R_BIT)

#define GAMMA_CTRL_MASK  (GAMMA_R_MASK | GAMMA_G_MASK | GAMMA_B_MASK | GAMMA_A_MASK)
#define SIGN_EXPAND_MASK (EXPAND_R_MASK | EXPAND_G_MASK | EXPAND_B_MASK | EXPAND_A_MASK)
#define SEXT_MASK        (SEXT_R_MASK | SEXT_G_MASK | SEXT_B_MASK | SEXT_A_MASK)
#define FILTERED_MASK    (FILTERED_MAG_BIT | FILTERED_MIN_BIT)

#define FORMAT_FEATURE_SIGNED                 (1 << FORMAT_FEATURE_SIGNED_BIT)
#define FORMAT_FEATURE_GAMMA                  (1 << FORMAT_FEATURE_GAMMA_BIT)
#define FORMAT_FEATURE_BIASED_RENORMALIZATION (1 << FORMAT_FEATURE_BIASED_RENORMALIZATION_BIT)
#define FORMAT_FEATURE_16BIT_CHANNELS         (1 << FORMAT_FEATURE_16BIT_CHANNELS_BIT)
#define FORMAT_FEATURE_MASK (FORMAT_FEATURE_SIGNED | FORMAT_FEATURE_GAMMA | FORMAT_FEATURE_BIASED_RENORMALIZATION | FORMAT_FEATURE_16BIT_CHANNELS)

#ifdef _ENABLE_TEXTURE_EXPAND
	// NOTE: BX2 expansion overrides GAMMA correction
	uint _texture_flag_override = 0;
	uint _texture_flag_erase = 0;
	bool _texture_bx2_active = false;
	#define _enable_texture_expand(index) \
		do { \
			if (_test_bit(TEX_PARAM(index).flags, FORMAT_FEATURE_BIASED_RENORMALIZATION_BIT)) { \
				_texture_flag_override = SIGN_EXPAND_MASK & (_get_bits(TEX_PARAM(index).remap, 16, 4) << EXPAND_A_BIT); \
				_texture_flag_erase = GAMMA_CTRL_MASK; \
				_texture_bx2_active = true; \
			} \
		} while (false)
	#define _disable_texture_expand() \
		do { \
			_texture_flag_override = 0; \
			_texture_flag_erase = 0; \
			_texture_bx2_active = false; \
		} while (false)
	#define TEX_FLAGS(index) ((TEX_PARAM(index).flags & ~(_texture_flag_erase)) | _texture_flag_override)
#elif defined(_ENABLE_TEXTURE_ALPHA_KILL) || defined(_ENABLE_FORMAT_CONVERSION) || defined(_ENABLE_DEPTH_FORMAT_RECONSTRUCTION) || defined(_ENABLE_TEXTURE_MULTISAMPLE)
	#define TEX_FLAGS(index) (TEX_PARAM(index).flags)
#else
	#define TEX_FLAGS(index) 0
#endif

#define TEX_NAME(index) tex##index
#define TEX_NAME_STENCIL(index) tex##index##_stencil

#define COORD_SCALE1(index, coord1) _texcoord_xform(coord1, TEX_PARAM(index))
#define COORD_SCALE2(index, coord2) _texcoord_xform(coord2, TEX_PARAM(index))
#define COORD_SCALE3(index, coord3) _texcoord_xform(coord3, TEX_PARAM(index))
#define COORD_PROJ1(index, coord2) COORD_SCALE1(index, coord2.x / coord2.y)
#define COORD_PROJ2(index, coord3) COORD_SCALE2(index, coord3.xy / coord3.z)
#define COORD_PROJ3(index, coord4) COORD_SCALE3(index, coord4.xyz / coord4.w)

#ifdef _ENABLE_TEX1D
#define TEX1D(index, coord1) _process_texel(texture(TEX_NAME(index), COORD_SCALE1(index, coord1)), TEX_FLAGS(index))
#define TEX1D_BIAS(index, coord1, bias) _process_texel(texture(TEX_NAME(index), COORD_SCALE1(index, coord1), bias), TEX_FLAGS(index))
#define TEX1D_LOD(index, coord1, lod) _process_texel(textureLod(TEX_NAME(index), COORD_SCALE1(index, coord1), lod), TEX_FLAGS(index))
#define TEX1D_GRAD(index, coord1, dpdx, dpdy) _process_texel(textureGrad(TEX_NAME(index), COORD_SCALE1(index, coord1), dpdx, dpdy), TEX_FLAGS(index))
#define TEX1D_PROJ(index, coord4) _process_texel(texture(TEX_NAME(index), COORD_PROJ1(index, coord4.xw)), TEX_FLAGS(index))
#endif

#ifdef _ENABLE_TEX2D
#define TEX2D(index, coord2) _process_texel(texture(TEX_NAME(index), COORD_SCALE2(index, coord2)), TEX_FLAGS(index))
#define TEX2D_BIAS(index, coord2, bias) _process_texel(texture(TEX_NAME(index), COORD_SCALE2(index, coord2), bias), TEX_FLAGS(index))
#define TEX2D_LOD(index, coord2, lod) _process_texel(textureLod(TEX_NAME(index), COORD_SCALE2(index, coord2), lod), TEX_FLAGS(index))
#define TEX2D_GRAD(index, coord2, dpdx, dpdy) _process_texel(textureGrad(TEX_NAME(index), COORD_SCALE2(index, coord2), dpdx, dpdy), TEX_FLAGS(index))
#define TEX2D_PROJ(index, coord4) _process_texel(texture(TEX_NAME(index), COORD_PROJ2(index, coord4.xyw)), TEX_FLAGS(index))
#endif

#ifdef _ENABLE_SHADOW
#ifdef _EMULATED_TEXSHADOW
	#define SHADOW_COORD(index, coord3) _texcoord_xform_shadow(coord3, TEX_PARAM(index))
	#define SHADOW_COORD4(index, coord4) _texcoord_xform_shadow(coord4, TEX_PARAM(index))
	#define SHADOW_COORD_PROJ(index, coord4) _texcoord_xform_shadow(coord4.xyz / coord4.w, TEX_PARAM(index))

	#define TEX2D_SHADOW(index, coord3) texture(TEX_NAME(index), SHADOW_COORD(index, coord3))
	#define TEX3D_SHADOW(index, coord4) texture(TEX_NAME(index), SHADOW_COORD4(index, coord4))
	#define TEX2D_SHADOWPROJ(index, coord4) texture(TEX_NAME(index), SHADOW_COORD_PROJ(index, coord4))
#else
	#define COORD_PROJ3_SHADOW(index, coord4) vec3(COORD_PROJ2(index, coord4.xyw), coord4.z / coord4.w)
	#define TEX2D_SHADOW(index, coord3) texture(TEX_NAME(index), vec3(COORD_SCALE2(index, coord3.xy), coord3.z))
	#define TEX3D_SHADOW(index, coord4) texture(TEX_NAME(index), vec4(COORD_SCALE3(index, coord4.xyz), coord4.w))
	#define TEX2D_SHADOWPROJ(index, coord4) texture(TEX_NAME(index), COORD_PROJ3_SHADOW(index, coord4))
#endif
#endif

#ifdef _ENABLE_TEX3D
#define TEX3D(index, coord3) _process_texel(texture(TEX_NAME(index), COORD_SCALE3(index, coord3)), TEX_FLAGS(index))
#define TEX3D_BIAS(index, coord3, bias) _process_texel(texture(TEX_NAME(index), COORD_SCALE3(index, coord3), bias), TEX_FLAGS(index))
#define TEX3D_LOD(index, coord3, lod) _process_texel(textureLod(TEX_NAME(index), COORD_SCALE3(index, coord3), lod), TEX_FLAGS(index))
#define TEX3D_GRAD(index, coord3, dpdx, dpdy) _process_texel(textureGrad(TEX_NAME(index), COORD_SCALE3(index, coord3), dpdx, dpdy), TEX_FLAGS(index))
#define TEX3D_PROJ(index, coord4) _process_texel(texture(TEX_NAME(index), COORD_PROJ3(index, coord4).xyz), TEX_FLAGS(index))
#endif

#ifdef _ENABLE_TEX1D
float _texcoord_xform(const in float coord, const in sampler_info params)
{
	float result = fma(coord, params.scale_x, params.bias_x);
	if (_test_bit(params.flags, CLAMP_COORDS_BIT))
	{
		result = clamp(result, params.clamp_min_x, params.clamp_max_x);
	}

	return result;
}
#endif

#ifdef _ENABLE_TEX2D
vec2 _texcoord_xform(const in vec2 coord, const in sampler_info params)
{
	vec2 result = fma(
		coord,
		vec2(params.scale_x, params.scale_y),
		vec2(params.bias_x, params.bias_y)
	);

	if (_test_bit(params.flags, CLAMP_COORDS_BIT))
	{
		result = clamp(
			result,
			vec2(params.clamp_min_x, params.clamp_min_y),
			vec2(params.clamp_max_x, params.clamp_max_y)
		);
	}

	return result;
}
#endif

#if defined(_ENABLE_TEX3D) || defined(_ENABLE_SHADOWPROJ)
vec3 _texcoord_xform(const in vec3 coord, const in sampler_info params)
{
	vec3 result = fma(
		coord,
		vec3(params.scale_x, params.scale_y, params.scale_z),
		vec3(params.bias_x, params.bias_y, params.bias_z)
	);

	// NOTE: Coordinate clamping not supported for CUBE and 3D textures
	return result;
}
#endif

#if defined(_ENABLE_SHADOW) && defined(_EMULATED_TEXSHADOW)
#ifdef _ENABLE_TEX2D
vec3 _texcoord_xform_shadow(const in vec3 coord3, const in sampler_info params)
{
	vec3 result;
	if (_test_bit(params.flags, DEPTH_FLOAT))
	{
		// Depth-float buffer, extended range supported
		result.z = coord3.z;
	}
	else
	{
		// Clamp to MAX_DEPTH simulate UINT buffer behavior
		result.z = min(coord3.z, 1.);
	}

	result.xy = _texcoord_xform(coord3.xy, params);
	return result;
}
#endif // TEX2D

#ifdef _ENABLE_TEX3D
vec4 _texcoord_xform_shadow(const in vec4 coord4, const in sampler_info params)
{
	vec4 result;
	if (_test_bit(params.flags, DEPTH_FLOAT))
	{
		// Depth-float buffer, extended range supported
		result.w = coord4.w;
	}
	else
	{
		// Clamp to MAX_DEPTH to simulate UINT buffer behavior
		result.w = min(coord4.w, 1.);
	}

	result.xyz = _texcoord_xform(coord4.xyz, params);
	return result;
}
#endif // TEX3D

#endif // _EMULATE_SHADOW

#ifdef _ENABLE_FORMAT_CONVERSION

vec4 _sext_unorm8x4(const in vec4 x)
{
	// TODO: Handle clamped sign-extension
	const uint shift = 32 - 8; // sext 8-bit value into 32-bit container
	const uvec4 ubits = uvec4(floor(fma(x, vec4(255.f), vec4(0.5f))));
	const ivec4 ibits = ivec4(ubits << shift);
	return (ibits >> shift) / 127.f;
}

vec4 _sext_unorm16x4(const in vec4 x)
{
	// TODO: Handle clamped sign-extension
	const uint shift = 32 - 16; // sext 16-bit value into 32-bit container
	const uvec4 ubits = uvec4(floor(fma(x, vec4(65535.f), vec4(0.5f))));
	const ivec4 ibits = ivec4(ubits << shift);
	return (ibits >> shift) / 32767.f;
}

vec4 _process_texel(in vec4 rgba, const in uint control_bits)
{
	if ((control_bits & ~FORMAT_FEATURE_MASK) == 0u)
	{
		return rgba;
	}

#ifdef _ENABLE_TEXTURE_ALPHA_KILL
	if (_test_bit(control_bits, ALPHAKILL))
	{
		// Alphakill
		if (rgba.a < 0.000001)
		{
			_kill();
			return rgba;
		}
	}
#endif

	if (_test_bit(control_bits, RENORMALIZE))
	{
		// Renormalize to 8-bit (PS3) accuracy
		rgba = floor(rgba * 255.);
		rgba /= 255.;
	}

	uvec4 mask;
	vec4 convert;

	uint op_mask = control_bits & uint(SEXT_MASK);
	uint ch_mask = 0xFu;

	if (op_mask != 0u)
	{
		// Sign-extend the input signal
		mask = uvec4(op_mask) & uvec4(SEXT_R_MASK, SEXT_G_MASK, SEXT_B_MASK, SEXT_A_MASK);
		if (_test_bit(control_bits, FORMAT_FEATURE_16BIT_CHANNELS_BIT))
			convert = _sext_unorm16x4(rgba);
		else
			convert = _sext_unorm8x4(rgba);
		rgba = _select(rgba, convert, notEqual(mask, uvec4(0)));
		ch_mask &= ~(op_mask >> SEXT_A_BIT);
	}

	op_mask = control_bits & uint(GAMMA_CTRL_MASK) & (ch_mask << GAMMA_A_BIT);
	if (op_mask != 0u)
	{
		// Gamma correction
		mask = uvec4(op_mask) & uvec4(GAMMA_R_MASK, GAMMA_G_MASK, GAMMA_B_MASK, GAMMA_A_MASK);
		convert = srgb_to_linear(rgba);
		rgba = _select(rgba, convert, notEqual(mask, uvec4(0)));
		ch_mask &= ~(op_mask >> GAMMA_A_BIT);
	}

	op_mask = control_bits & uint(SIGN_EXPAND_MASK) & (ch_mask << EXPAND_A_BIT);
	if (op_mask != 0u)
	{
		// Expand to signed normalized by decompressing the signal
		mask = uvec4(op_mask) & uvec4(EXPAND_R_MASK, EXPAND_G_MASK, EXPAND_B_MASK, EXPAND_A_MASK);
#ifdef _ENABLE_TEXTURE_EXPAND
		if (_texture_bx2_active)
			convert = (rgba * 2.f - 1.f);
		else
#endif
		if (_test_bit(control_bits, FORMAT_FEATURE_16BIT_CHANNELS_BIT))
			convert = (floor(fma(rgba, vec4(65535.f), vec4(0.5f))) - 32768.f) / 32767.f;
		else
			convert = (floor(fma(rgba, vec4(255.f), vec4(0.5f))) - 128.f) / 127.f;
		rgba = _select(rgba, convert, notEqual(mask, uvec4(0)));
	}

	return rgba;
}

#elif defined(_ENABLE_TEXTURE_ALPHA_KILL)

vec4 _process_texel(in vec4 rgba, const in uint control_bits)
{
	if (_test_bit(control_bits, ALPHAKILL))
	{
		// Alphakill
		if (rgba.a < 0.000001)
		{
			_kill();
			return rgba;
		}
	}

	return rgba;
}

#else

#define _process_texel(rgba, control) rgba

#endif // _ENABLE_FORMAT_CONVERSION

vec4 precision_clamp(vec4 x, float _min, float _max)
{
	// Treat NaNs as 0
	bvec4 nans = isnan(x);
	x = _select(x, vec4(0.), nans);
	return clamp(x, _min, _max);
}

vec2 clamp16(vec2 val){ return unpackHalf2x16(packHalf2x16(val)); }
vec4 clamp16(vec4 val){ return vec4(clamp16(val.xy), clamp16(val.zw)); }

#define _builtin_lit lit_legacy
#define _builtin_log2 log2
#define _builtin_normalize(x) (length(x) > 0? normalize(x) : x)
#define _builtin_sqrt(x) sqrt(abs(x))
#define _builtin_rcp(x) (1. / x)
#define _builtin_rsq(x) (1. / _builtin_sqrt(x))
#define _builtin_div(x, y) (x / y)
#define _builtin_floor floor

vec4 _builtin_divsq(vec4 a, float b)
{
	vec4 tmp = a / _builtin_sqrt(b);
	vec4 choice = abs(a);
	return _select(a, tmp, greaterThan(choice, vec4(0.)));
}

vec4 h0 = vec4(0.), h4 = vec4(0.), h6 = vec4(0.), h8 = vec4(0.);
void fs_main()
{
	vec4 h1 = vec4(0.);
	vec4 h3 = vec4(0.);
	vec4 cc0;
	vec4 r2 = vec4(0.);
	vec4 r1 = vec4(0.);
	vec4 r0 = vec4(0.);
	vec4 h2 = vec4(0.);
	vec4 r3 = vec4(0.);
	vec4 h5 = vec4(0.);
	vec4 h7 = vec4(0.);
	const sampler_info texture_parameters_0 = texture_parameters[texture_base_index + 0];
	const sampler_info texture_parameters_1 = texture_parameters[texture_base_index + 1];
	const sampler_info texture_parameters_2 = texture_parameters[texture_base_index + 2];
	const sampler_info texture_parameters_3 = texture_parameters[texture_base_index + 3];
	const sampler_info texture_parameters_4 = texture_parameters[texture_base_index + 4];
	const sampler_info texture_parameters_5 = texture_parameters[texture_base_index + 5];
	const sampler_info texture_parameters_6 = texture_parameters[texture_base_index + 6];
	h1 = TEX2D(3, (tc2 * gl_FragCoord.w).xy);
	h3.xyz = _builtin_normalize((tc1 * gl_FragCoord.w).xyz).xyzz.xyz;
	h0.xyz = clamp16(fma(h1, _fetch_constant(0).xxxx, _fetch_constant(0).yyyy)).xyz;
	cc0.w = vec4(lessThan(CMP_FIXUP(abs(h3.zzzz)), CMP_FIXUP(_fetch_constant(1).zzzz))).w;
	r2.zw = _builtin_div(_fetch_constant(2).xxxy, h3.zzzz.x).zw;
	r1.x = TEX2D(0, (tc2 * gl_FragCoord.w).xy).x;
	cc0.x = vec4(greaterThan(CMP_FIXUP(h1.wwww), CMP_FIXUP(_fetch_constant(3).xxxx))).x;
	h1.xyz = _builtin_normalize(h0.xyz).xyzz.xyz;
	h6.x = clamp16(vec4(dot(h3.xyz, h1.xyz))).x;
	r1.xyz = ((tc0 * gl_FragCoord.w) * r1.xxxx).xyz;
	r0.z = vec4(dot(r1.xyz, r1.xyz)).z;
	h2.w = clamp16((h1 * _fetch_constant(4).xxxx)).w;
	r3.y = _builtin_rsq(r0.zzzz.x).xxxx.y;
	h2.x = clamp16(vec4(dot(h0.xyz, h0.xyz))).x;
	h2.w = clamp16(_builtin_floor(h2)).w;
	h3.x = precision_clamp((h6 * h6), 0., 1.).x;
	h6.xy = clamp16(fma(h2.wwww, _fetch_constant(5).xxxx, _fetch_constant(5).yzzw)).xy;
	r3.w = _builtin_div(_fetch_constant(6), r3.yyyy.x).w;
	r0.x = (h3.zzzz * r3.wwww).x;
	h3.w = clamp16((_builtin_divsq(abs(h2.xxxx), h2.x) * 4.)).w;
	r1.xy = (r0.xxxx * _fetch_constant(7).xyxx).xy;
	r0.z = exp2(-r1.xxxx).z;
	h3.y = h6.xxxx.y;
	h0 = TEX2D_LOD(6, h3.xy, _fetch_constant(8).xxxx.x);
	r0.w = exp2(-r1.yyyy.xxxx).w;
	h2 = TEX2D(5, (tc2 * gl_FragCoord.w).xy);
	h5.zw = fma(-r0, r2, r2).zw;
	h1 = clamp16((h0 * h0));
	h0.w = precision_clamp((h3 + _fetch_constant(9).xxxx), 0., 1.).w;
	h0.xyz = min(h2, _fetch_constant(10).yyyy).xyz;
	h4.xyz = h0.xyz;
	h0.w = clamp16((h0 * h0)).w;
	h0.w = clamp16(fma(h0, h1.yyyy, h1.xxxx)).w;
	h0.xyz = clamp16((h1.zzzz * h0)).xyz;
	h4.xyz = _select(h4.xyz, clamp16(fma(h0.wwww, _fetch_constant(11).yyyy, h0)).xyz, notEqual(CMP_FIXUP(cc0.xxxx), CMP_FIXUP(vec4(0.))).xyz);
	h3.y = clamp16(vec4(dot(h2.xyz, _fetch_constant(12).xyz))).y;
	r0.xy = _builtin_div(_fetch_constant(13).xyxx, r3.yyyy.x).xy;
	h5.xy = (r0 + _fetch_constant(14).zwzz).xy;
	h5.zw = _select(h5.zw, (r3.wwww * _fetch_constant(15).xxxy).zw, notEqual(CMP_FIXUP(cc0.wwww), CMP_FIXUP(vec4(0.))).zw);
	h0.w = h6.yyyy.w;
	h0.z = h3.xxxx.z;
	h3.x = max(h3.yyyy, _fetch_constant(16).xxxx).x;
	h2.xyz = clamp16(_builtin_div(h2, h3.x)).xyz;
	h6.xyz = clamp16((h2.wwww * h2)).xyz;
	h2.w = clamp16((h5.zzzz + h5)).w;
	h5.xyz = TEX2D(1, h5.xy).xyz;
	h5.xyz = clamp16((h5 * h2.wwww)).xyz;
	h3.xyz = clamp16(_fetch_constant(17).xxxx).xyz;
	h3.xyz = _select(h3.xyz, min(h6, _fetch_constant(18).xxxx).xyz, equal(CMP_FIXUP(cc0.xxxx), CMP_FIXUP(vec4(0.))).xyz);
	h6.x = clamp16(exp2(-h5.xxxx)).x;
	h2.w = clamp16((-h5.xxxx * _fetch_constant(19).xxxx)).w;
	h2.xyz = TEX2D(4, (tc2 * gl_FragCoord.w).xy).xyz;
	h2.xyz = clamp16((h2 * h2)).xyz;
	h5.x = clamp16(exp2(h2.wwww.xxxx)).x;
	h0 = TEX2D_LOD(6, h0.zwzz.xy, _fetch_constant(20).xxxx.x);
	h0 = clamp16((h0 * h0));
	h2.w = clamp16(vec4(dot(h2.xyz, _fetch_constant(21).xyz))).w;
	h0.xyz = clamp16((h0 * h2.wwww)).xyz;
	h7.xyz = clamp16((h2 * h1.wwww)).xyz;
	h6.y = clamp16(exp2(-h5.yyyy.xxxx)).y;
	h0.xyz = clamp16(fma(h7, _fetch_constant(22).xxxx, h0)).xyz;
	h1.w = clamp16((-h5.yyyy * _fetch_constant(23).yyyy)).w;
	h0.xyz = clamp16((h1 + h0)).xyz;
	h5.y = clamp16(exp2(h1.wwww.xxxx)).y;
	h0.xyz = clamp16((h0 * h3)).xyz;
	h2.xyz = clamp16((h2 * h0.wwww)).xyz;
	h6.z = clamp16(exp2(-h5.zzzz.xxxx)).z;
	h2.w = clamp16((-h5.zzzz * _fetch_constant(24).zzzz)).w;
	h2.xyz = h2.xyz;
	h4.xyz = clamp16(fma(h2, h4, h0)).xyz;
	h5.z = clamp16(exp2(h2.wwww.xxxx)).z;
	h1 = TEX2D(2, (tc2 * gl_FragCoord.w).zwzz.xy);
	h1.xyz = clamp16(fma(-h1, h6, h1)).xyz;
	h0.w = clamp16((h1 * _fetch_constant(25).xxxx)).w;
	h2.xyz = clamp16(fma(-h0.wwww, h6, h1.wwww)).xyz;
	h0.w = clamp16(_fetch_constant(26).xxxx).w;
	h1.xyz = clamp16(fma(h2, _fetch_constant(27), h1)).xyz;
	h0.xyz = clamp16((h4 * h5)).xyz;
	h1.xyz = clamp16((h1 * _fetch_constant(28).xxxx)).xyz;
	h0.xyz = clamp16(fma(h1, _fetch_constant(29).xxxx, h0)).xyz;

}

void main()
{


#ifdef _ENABLE_POLYGON_STIPPLE
	// Convert x,y to linear address
	const uvec2 stipple_coord = uvec2(gl_FragCoord.xy) % uvec2(32, 32);
	const uint address = stipple_coord.y * 32u + stipple_coord.x;
	const uint bit_offset = (address & 31u);
#ifdef VULKAN
	// In vulkan we have a unified array with a dynamic offset
	const uint word_index = _get_bits(address, 7, 3) + _fs_stipple_pattern_array_offset;
#else
	const uint word_index = _get_bits(address, 7, 3);
#endif
	const uint sub_index = _get_bits(address, 5, 2);

	if (!_test_bit(stipple_pattern[word_index][sub_index], int(bit_offset)))
	{
		_kill();
	}
#endif

#ifdef _ENABLE_PROGRAMMABLE_BLENDING
	vec4 mrt_color[4];
	for (int n = 0; n < framebufferCount; ++n)
	{
		mrt_color[n] = subPassLoad(mrtAttachments[n]);
	}
#endif

	fs_main();



#ifdef _DISABLE_EARLY_DISCARD
	if (_fragment_discard)
	{
		discard;
	}
#endif

#ifdef _ENABLE_FRAMEBUFFER_SRGB
	col0.rgb = _mrt_color_t(linear_to_srgb(col0)).rgb;
	col1.rgb = _mrt_color_t(linear_to_srgb(col1)).rgb;
	col2.rgb = _mrt_color_t(linear_to_srgb(col2)).rgb;
	col3.rgb = _mrt_color_t(linear_to_srgb(col3)).rgb;
#endif

#ifdef _ENABLE_ROP_OUTPUT_ROUNDING
	col0 = round_to_8bit(col0);
	col1 = round_to_8bit(col1);
	col2 = round_to_8bit(col2);
	col3 = round_to_8bit(col3);
#endif

	// Post-output stages
	// Alpha Testing
#ifdef _ENABLE_ALPHA_TEST
	const uint alpha_func = _get_bits(rop_control, ALPHA_TEST_FUNC_OFFSET, ALPHA_TEST_FUNC_LENGTH);
	if (!comparison_passes(col0.a, alpha_ref, alpha_func))
	{
		discard;
	}
#endif

#ifdef _ENABLE_ALPHA_TO_COVERAGE_TEST
	if (!coverage_test_passes(col0))
	{
		discard;
	}
#endif

#ifdef _ENABLE_PROGRAMMABLE_BLENDING
	switch (framebufferCount)
	{
		case 4:
			col3 = do_blend(col3, mrt_color[3]);
			// Fallthrough
		case 3:
			col2 = do_blend(col2, mrt_color[2]);
			// Fallthrough
		case 2:
			col1 = do_blend(col1, mrt_color[1]);
			// Fallthrough
		default:
			col0 = do_blend(col0, mrt_color[0]);
			break;
	}
#endif

	// D1 TEST: sanitize NaN/Inf in fragment outputs. Disabled by default because
	// this is still diagnostic behavior, not a verified renderer fix.
#ifdef D1_ENABLE_ROP_OUTPUT_SANITIZE
	col0 = mix(col0, vec4(0.0), isnan(col0)); col0 = mix(col0, vec4(0.0), isinf(col0));
	col1 = mix(col1, vec4(0.0), isnan(col1)); col1 = mix(col1, vec4(0.0), isinf(col1));
	col2 = mix(col2, vec4(0.0), isnan(col2)); col2 = mix(col2, vec4(0.0), isinf(col2));
	col3 = mix(col3, vec4(0.0), isnan(col3)); col3 = mix(col3, vec4(0.0), isinf(col3));
#endif

	// Commit
	ocol0 = col0;
	ocol1 = col1;
	ocol2 = col2;
	ocol3 = col3;
}
