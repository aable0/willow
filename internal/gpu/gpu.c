#include <stdio.h>
#include <string.h>
#include <EGL/egl.h>
#include <EGL/eglext.h>
#include <GLES3/gl3.h>
#include "gpu.h"

#define STR(...) #__VA_ARGS__
#define HEAD "#version 300 es\nprecision highp float; precision highp int; precision highp sampler2D; precision highp usampler2D; precision highp isampler2D;\n"

// Shared by all programs. Must agree with canvas.go, scene.go and frame.go.
static const char *common = HEAD STR(
	uniform vec2 size;
	uniform float U[24];
	uniform vec4 pal[48];
	uniform sampler2D patches;
	vec4 at(ivec2 p) { return vec4((vec2(p) + 0.5) / size * 2.0 - 1.0, 0.0, 1.0); }
	int rnd(float v) { return int(floor(v + 0.5)); }
	float hash2(int x, int y) {
		uint h = uint(x) * 374761393u + uint(y) * 668265263u;
		h = (h ^ (h >> 13)) * 1274126177u;
		return float((h ^ (h >> 16)) & 65535u) / 65536.0;
	}
	int seasonAt(float h) { return int(floor(U[0] + (h - 0.5) * 0.42) + 4.0) & 3; }
	vec4 grassPatch(int i) { return texelFetch(patches, ivec2(clamp(i, 0, int(U[12]) - 1), 0), 0); }
	int patchIndex(int x, int depth) { return int(float(x) + 1.3 * float(depth)) / 4; }
);

// The scene keeps in its alpha what a pixel belongs to, for the effects:
// 1 for sky and small things, and these two.
#define HILL 0.9
#define TREE 0.8
#define LEAF 0.7

static const char *full_vs = STR(
	void main() { gl_Position = vec4(gl_VertexID == 1 ? 3.0 : -1.0, gl_VertexID == 2 ? 3.0 : -1.0, 0.0, 1.0); });

static const char *hill_fs = STR(
	uniform sampler2D base;
	uniform usampler2D hill;
	uniform isampler2D ridge;
	uniform sampler2D clouds;
	out vec4 color;
	const int bayer[16] = int[16](0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5);
	void main() {
		ivec2 p = ivec2(gl_FragCoord.xy);
		vec4 b = texelFetch(base, p, 0);
		if (b.a > 0.0) { color = b; return; }
		int depth = p.y - texelFetch(ridge, ivec2(p.x, 0), 0).x;
		uvec4 h = texelFetch(hill, p, 0);
		int t = int(h.x);
		float dither = (float(bayer[(p.y & 3) * 4 + (p.x & 3)]) + 0.5) / 16.0;
		if (t > 0 && depth > 0 && float(h.z) < grassPatch(patchIndex(p.x, depth)).z * U[16] * 200.0) t--;
		float s = texelFetch(clouds, ivec2(p.x + 2 * depth, 0), 0).x;
		if (s > 0.0 && s > dither) t = min(t + 1, 3);
		if (U[11] > 0.5) {
			vec2 d2 = (vec2(p) - vec2(U[8], U[9])) / vec2(U[10] + 4.0, U[10] * 0.17 + 2.0);
			float d = dot(d2, d2);
			if (d < 1.0 && (d < 0.75 || dither > (d - 0.75) * 4.0)) t = min(t + 1, 3);
		}
		if (int(h.w) < int(U[1] * 1.05 * 255.0)) color = pal[16 + (t == 3 && h.y < 128u ? 2 : t)];
		else color = pal[seasonAt(float(h.y) / 255.0) * 4 + t];
	});

static const char *limb_vs = STR(
	layout(location = 0) in vec4 ends;
	layout(location = 1) in vec2 radii;
	layout(location = 2) in ivec2 idord;
	flat out vec4 e; flat out vec2 r; flat out int id;
	void main() {
		e = ends; r = radii; id = idord.x;
		float m = max(r.x, r.y) + 2.0;
		vec2 lo = min(e.xy, e.zw) - m;
		vec2 hi = max(e.xy, e.zw) + m;
		vec2 c = vec2((gl_VertexID & 1) == 0 ? lo.x : hi.x, gl_VertexID < 2 ? lo.y : hi.y);
		gl_Position = vec4(c / size * 2.0 - 1.0, float(idord.y) / 8192.0, 1.0);
	});
static const char *limb_fs = STR(
	uniform isampler2D ridge;
	flat in vec4 e; flat in vec2 r; flat in int id;
	out vec4 color;
	void main() {
		ivec2 p = ivec2(gl_FragCoord.xy);
		vec2 d = e.zw - e.xy;
		vec2 q = vec2(p) - e.xy;
		float l2 = dot(d, d) + 1e-9;
		float u = clamp(dot(q, d) / l2, 0.0, 1.0);
		vec2 o = q - d * u;
		float rad = r.x + (r.y - r.x) * u;
		if (dot(o, o) > rad * rad || p.y > texelFetch(ridge, ivec2(p.x, 0), 0).y) discard;
		float across = (o.x * d.y - o.y * d.x) / sqrt(l2) / max(rad, 1.0);
		float v = (-o.x * 0.80 - o.y * 0.60) / max(rad, 0.8);
		if (rad > 1.7 && hash2(int(floor(across * rad / 1.3)) + id / 3 * 13, id / 2 + int(u * 1.6)) < 0.30) v -= 0.55;
		if (float(p.y) < U[6] + 4.0 && U[7] > 0.3) v -= 0.45;
		int t = v > 0.62 ? 4 : v > 0.12 ? 3 : v > -0.45 ? 2 : v < -0.95 ? 0 : 1;
		color = pal[40 + t];
	});

static const char *dot_vs = STR(
	layout(location = 0) in ivec2 pos;
	layout(location = 1) in int order;
	layout(location = 2) in vec4 tint;
	flat out vec4 c;
	void main() {
		gl_Position = at(pos); gl_Position.z = float(order) / 8192.0; gl_PointSize = 1.0;
		c = order > 0 && order < 8000 ? vec4(tint.rgb, 0.8) : tint;
	});
static const char *flat_fs = STR(
	flat in vec4 c;
	out vec4 color;
	void main() { color = c; });

static const char *leaf_vs = STR(
	layout(location = 0) in vec4 a;  // node, dx, dy, phase
	layout(location = 1) in vec4 b;  // slow, fast, hue, rank
	layout(location = 2) in vec2 s;  // tone, shape
	layout(location = 3) in uint grown;
	uniform sampler2D nodes;
	flat out vec4 c;
	const ivec2 marks[28] = ivec2[28](
		ivec2(0, 0), ivec2(1, 0), ivec2(0, 1), ivec2(99), ivec2(0, 0), ivec2(-1, 0), ivec2(0, 1), ivec2(99),
		ivec2(0, 0), ivec2(1, 0), ivec2(1, 1), ivec2(99), ivec2(0, 0), ivec2(1, 0), ivec2(-1, 1), ivec2(0, 1),
		ivec2(0, 0), ivec2(1, 0), ivec2(99), ivec2(99), ivec2(0, 0), ivec2(0, 1), ivec2(1, 1), ivec2(99),
		ivec2(0, 0), ivec2(1, 0), ivec2(0, 1), ivec2(1, 1));
	int ramp(float hue) {
		float t = U[0] + (hue - 0.5) * 0.36;
		if (U[0] > 3.0 && U[0] <= 3.5) return 3;
		if (U[0] > 3.5 || t < 0.62) return 0;
		if (t < 2.22 && U[0] < 3.0) return 1;
		return hue > 0.52 ? 3 : 2;
	}
	void main() {
		ivec2 m = marks[int(s.y) * 4 + gl_VertexID];
		uint n = grown == 3u ? 4u : grown;
		gl_PointSize = 1.0;
		c = vec4(0.0);
		if (uint(gl_VertexID) >= n || m.x == 99) { gl_Position = vec4(9.0, 9.0, 9.0, 1.0); return; }
		vec4 nd = texelFetch(nodes, ivec2(int(a.x), 0), 0);
		vec4 air = texelFetch(nodes, ivec2(int(a.x), 1), 0);
		vec2 o = a.yz * U[3];
		float sway = sin(U[2] * b.x + a.w) * 0.35;
		float fast = sin(U[2] * b.y + a.w * 3.0) * air.z;
		int x = rnd(nd.x + o.x * nd.w + o.y * nd.z + sway + fast * 0.7 + air.x * 1.4);
		int y = rnd(nd.y - o.y * nd.w + o.x * nd.z + fast * 0.5 - U[4] - air.y * 1.2);
		int tone = int(s.x);
		if (tone < 4) {
			float sheen = grassPatch(patchIndex(max(x, 0), max(0, (y - 20) / 2))).z * 0.55 + U[5] * 0.35;
			if (b.z * 0.5 + b.w * 0.5 < sheen - 0.08) tone++;
			if (U[5] > 0.04 && sin(U[2] * b.x + a.w * 5.0) > 1.0 - 0.3 * U[5]) tone = min(tone + 2, 4);
		}
		c = pal[20 + ramp(b.z) * 5 + tone];
		gl_Position = at(ivec2(x, y) + m);
	});

// Each blade is a run of points from root to tip, four per row so that a
// strongly bent blade has no holes, and two more for a flower.
// U[14] is the number of rows, U[15] and U[16] how much the grass moves.
#define PER 4
static const char *blade_vs = STR(
	layout(location = 0) in vec4 a;  // x, y, height, tone
	layout(location = 1) in vec4 b;  // flower, patch, splay, phase
	layout(location = 2) in vec3 r;  // fixed random values
	flat out vec4 c;
	ivec2 spot(int k, float fh, float lean) {
		float f = float(k) / fh;
		return ivec2(int(a.x) + rnd(lean * f * f), int(a.y) - k + rnd(abs(lean) * 0.35 * f * f));
	}
	void main() {
		gl_PointSize = 1.0;
		gl_Position = vec4(9.0, 9.0, 9.0, 1.0);
		c = vec4(0.0);
		vec4 g = grassPatch(int(b.y)) * vec4(U[15], U[16], U[16], 1.0);
		int h = int(a.z);
		if (h > 2) h = max(2, rnd(a.z * (1.0 + 0.35 * g.y)));
		if (U[1] > 0.2) {
			if (r.x < U[1] * 0.8) return;
			h = max(1, h * 2 / 3);
		}
		float fh = float(h);
		float lean = b.z + g.x * (0.6 + 0.60 * fh) + b.z * max(0.0, -g.y) * 1.5
			+ sin(g.w + b.w) * (0.10 + 0.14 * min(abs(g.x), 1.0)) * fh * U[15];
		lean = clamp(lean, -1.1 * fh, 1.1 * fh);
		int k = gl_VertexID / 4;
		int part = gl_VertexID & 3;
		if (k == int(U[14])) {
			if (b.x < 0.5 || U[13] < 0.5 || part > 1) return;
			c = b.x > 1.5 ? pal[34] : pal[16];
			gl_Position = at(spot(h, fh, lean) + ivec2(part, -1));
			return;
		}
		if (k > h) return;
		ivec2 to = spot(k, fh, lean);
		ivec2 from = k == 0 ? to : spot(k - 1, fh, lean);
		if (abs(to.x - from.x) <= 1) {
			if (part < 3) return;
		} else {
			to = ivec2(floor(mix(vec2(from), vec2(to), float(part) / 3.0) + 0.5));
		}
		int tone = int(a.w);
		if (g.z > 0.15 + 0.6 * r.y) tone = max(0, tone - 1);
		float f = float(k) / fh;
		int shade = f > 0.72 ? tone : f > 0.35 ? tone + 1 : min(tone + 2, 3);
		c = pal[seasonAt(r.z) * 4 + shade];
		gl_Position = at(to);
	});

// Fills gaps of one or two pixels between leaves, see closeCrown in scene.go.
static const char *close_fs = STR(
	uniform sampler2D crown;
	out vec4 color;
	bool leaf(vec4 c) { return c.a < 0.75; }
	int brightness(vec4 c) { return int(c.r * 255.0 + 0.5) + int(c.g * 255.0 + 0.5) + int(c.b * 255.0 + 0.5); }
	bool between(ivec2 p, ivec2 way) {
		vec4 a = texelFetch(crown, p - way, 0);
		vec4 b = texelFetch(crown, p + way, 0);
		if (!leaf(a)) {
			a = texelFetch(crown, p - 2 * way, 0);
			if (!leaf(a) || !leaf(b)) return false;
		} else if (!leaf(b)) {
			b = texelFetch(crown, p + 2 * way, 0);
			if (!leaf(b)) return false;
		}
		color = brightness(b) < brightness(a) ? b : a;
		return true;
	}
	bool near(ivec2 p, ivec2 way) {
		for (int k = 1; k <= 4; k++) {
			ivec2 q = p + k * way;
			if (q.x < 0 || q.y < 0 || q.x >= int(size.x) || q.y >= int(size.y)) return false;
			if (leaf(texelFetch(crown, q, 0))) return true;
		}
		return false;
	}
	void main() {
		ivec2 p = ivec2(gl_FragCoord.xy);
		if (p.x < 2 || p.y < 2 || p.x >= int(size.x) - 2 || p.y >= int(size.y) - 2) discard;
		if (leaf(texelFetch(crown, p, 0))) discard;
		if (!between(p, ivec2(1, 0)) && !between(p, ivec2(0, 1))) discard;
		if (!near(p, ivec2(1, 0)) || !near(p, ivec2(-1, 0)) || !near(p, ivec2(0, 1)) || !near(p, ivec2(0, -1))) discard;
	});

static const char *over_fs = STR(
	uniform sampler2D over;
	out vec4 color;
	void main() { color = texelFetch(over, ivec2(gl_FragCoord.xy), 0); if (color.a == 0.0) discard; });

// Effects, see effects.go. The slots of X are named there.
static const char *effects = STR(
	uniform float X[15];
	uniform vec4 ink[12];
	uniform sampler2D scene;
	uniform sampler2D beams;
	uniform sampler2D base;
	const int bayer[16] = int[16](0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5);
	float ditherAt(ivec2 p) { return (float(bayer[(p.y & 3) * 4 + (p.x & 3)]) + 0.5) / 16.0; }
	bool inside(ivec2 p) { return p.x >= 0 && p.y >= 0 && p.x < int(size.x) && p.y < int(size.y); }
	bool isTree(vec4 c) { return c.a < 0.85; }
	bool isHill(vec4 c) { return c.a > 0.85 && c.a < 0.95; }
	float unpack(vec4 v) { return v.r + v.g / 255.0; }
);

// How much light reaches each spot past the crown, at half size and smoothed
// over time: leaves tremble, light shafts should not.
static const char *beam_fs = STR(
	out vec4 color;
	void main() {
		ivec2 q = ivec2(gl_FragCoord.xy);
		vec2 p = (vec2(q) + 0.5) * 2.0;
		vec2 d = vec2(X[0], X[1]) - p;
		float len = length(d);
		float reach = min(len, 150.0);
		float wood = 0.0;
		const int N = 30;
		for (int i = 0; i < N; i++) {
			ivec2 a = ivec2(p + d / max(len, 1.0) * reach * (float(i) + 0.5) / float(N));
			if (inside(a) && isTree(texelFetch(scene, a, 0))) wood += 1.0;
		}
		float open = exp(-wood / float(N) * reach / 14.0);
		float v = mix(unpack(texelFetch(beams, q, 0)), open, X[8]) * 254.0 / 255.0;
		float hi = floor(v * 255.0);
		color = vec4(hi / 255.0, v * 255.0 - hi, 0.0, 1.0);
	});

static const char *post_fs = STR(
	uniform vec3 flies[24];
	out vec4 color;
	float noise(float x) {
		int i = int(floor(x));
		float t = fract(x);
		t = t * t * (3.0 - 2.0 * t);
		return mix(hash2(i, 71), hash2(i + 1, 71), t);
	}
	float openAt(vec2 p) {
		vec2 q = p / 2.0 - 0.5;
		ivec2 a = ivec2(floor(q));
		vec2 t = q - vec2(a);
		ivec2 m = ivec2(size) / 2 - 1;
		float v00 = unpack(texelFetch(beams, clamp(a, ivec2(0), m), 0));
		float v10 = unpack(texelFetch(beams, clamp(a + ivec2(1, 0), ivec2(0), m), 0));
		float v01 = unpack(texelFetch(beams, clamp(a + ivec2(0, 1), ivec2(0), m), 0));
		float v11 = unpack(texelFetch(beams, clamp(a + ivec2(1, 1), ivec2(0), m), 0));
		return mix(mix(v00, v10, t.x), mix(v01, v11, t.x), t.y);
	}
	void main() {
		ivec2 p = ivec2(gl_FragCoord.xy);
		float dither = ditherAt(p);
		vec4 c = texelFetch(scene, p, 0);
		bool tree = isTree(c);
		bool hill = isHill(c);
		vec4 back = texelFetch(base, p, 0);
		bool open = back.a > 0.0 && c.rgb == back.rgb;
		if (X[5] > 0.0 && open && float(p.y) > size.y * 0.60) {
			float y = float(p.y);
			float amp = X[5] * smoothstep(size.y * 0.60, size.y * 0.78, y);
			// Hot air rises in slow ripples and lifts the outline of the hills.
			float s = sin(float(p.x) * 0.33 + sin(X[7] * 0.9 + y * 0.2) * 1.5) + 0.7 * sin(float(p.x) * 0.13 - X[7] * 1.7 + y * 0.5);
			ivec2 a = p + ivec2(0, rnd(s * amp * 0.75));
			if (inside(a)) {
				vec4 b = texelFetch(base, a, 0);
				if (b.a > 0.0) c.rgb = b.rgb;
			}
		}
		vec2 d = vec2(X[0], X[1]) - vec2(p);
		float len = length(d);
		float lit = 0.0;
		float seen = 1.0;
		if (X[2] > 0.0 || X[4] > 0.0) seen = openAt(vec2(p) + 0.5);
		if (X[2] > 0.0 && len > 7.5) {
			// Only behind the crown: light that found a gap between the leaves.
			float turn = atan(d.y, d.x) * 13.0;
			float gap = noise(turn + X[7] * 0.05) * 0.65 + noise(turn * 2.3 - X[7] * 0.08 + 40.0) * 0.35;
			float behind = smoothstep(0.15, 0.75, 1.0 - seen);
			float fall = 1.0 - smoothstep(X[13] * 0.35, X[13], len);
			float down = smoothstep(-0.05, 0.30, -d.y / len); // none into the sky
			lit = X[2] * behind * fall * down * smoothstep(0.50, 0.80, gap) * (tree ? 0.8 : 2.8);
		}
		if (X[3] > 0.0 && open && len > 7.5) {
			bool sky = false;
			for (int i = 1; i < 6; i++) if (distance(back.rgb, ink[i].rgb) < 0.003) sky = true;
			if (sky) lit += X[3] * 2.4 * (1.0 - smoothstep(7.0, X[14], len));
		}
		float steps = min(floor(lit + dither), 4.0);
		c.rgb = mix(c.rgb, ink[0].rgb, steps * 0.10);
		if (X[4] > 0.0 && (tree || hill)) {
			vec2 to = d / max(len, 1.0);
			ivec2 n = p + ivec2(rnd(to.x), rnd(to.y));
			if (inside(n)) {
				vec4 o = texelFetch(scene, n, 0);
				bool edge = !isTree(o) && !isHill(o) && (tree || texelFetch(base, n, 0).a > 0.0);
				// Single leaves get less than a solid edge, or the crown looks sprinkled.
				ivec2 behind_p = p - ivec2(rnd(to.x), rnd(to.y));
				float solid = !tree || inside(behind_p) && isTree(texelFetch(scene, behind_p, 0)) ? 0.75 : 0.30;
				if (edge) c.rgb = mix(c.rgb, ink[0].rgb, X[4] * solid * smoothstep(0.25, 0.8, seen));
			}
		}
		for (int i = 0; i < int(X[9]); i++) {
			float r = distance(flies[i].xy, vec2(p));
			if (flies[i].z > 2.5) { // a lantern: wide, warm, not on its own paper
				float wide = 6.0 + (flies[i].z - 3.0);
				if (r > 2.9 && r < wide) c.rgb = mix(c.rgb, vec3(0.95, 0.66, 0.30), floor((wide - r) / wide * 1.9 + dither) * 0.15);
				continue;
			}
			if (r < 0.5 || r > 5.0) continue;
			float glow = (r < 1.6 ? 2.0 : (5.0 - r) * 0.42) * (flies[i].z > 1.5 ? 1.0 : 0.45);
			c.rgb = mix(c.rgb, vec3(0.86, 0.90, 0.42), min(floor(glow + dither), 2.0) * 0.16);
		}
		if (X[6] > 0.0) {
			vec2 u = (vec2(p) + 0.5) / size - 0.5;
			float far = length(u * vec2(1.0, 0.92)) - 0.50;
			c.rgb *= 1.0 - 0.08 * min(floor(max(far, 0.0) * 10.0 * X[6] + dither), 2.0);
		}
		if (X[10] > 0.0) {
			float grey = dot(c.rgb, vec3(0.30, 0.59, 0.11));
			float u = clamp((grey - X[11]) / max(X[12] - X[11], 0.02), 0.0, 1.0) * (X[10] - 1.0);
			// Leaves move too much for a full dither.
			c.rgb = ink[6 + int(min(floor(u + (tree ? 0.5 + (dither - 0.5) * 0.4 : dither)), X[10] - 1.0))].rgb;
		}
		color = vec4(c.rgb, 1.0);
	});

enum { P_HILL, P_LIMB, P_DOT, P_LEAF, P_CLOSE, P_BLADE, P_OVER, P_BEAM, P_POST, NPROG };
enum { T_BASE, T_OVER, T_HILL, T_RIDGE, T_PATCH, T_CLOUD, T_NODE, T_CROWN, T_OUT, T_BEAMS, T_POST, T_BEAM0, T_BEAM1, NTEX };
enum { B_LIMB, B_DOT, B_FRONT, B_LEAF, B_GROWN, B_BLADE, NBUF };
static GLuint prog[NPROG], tex[NTEX], buf[NBUF], vao[NPROG], vao_front, fbo, fbo_post, depth;
static GLint loc_u[NPROG], loc_pal[NPROG], loc_x[NPROG], loc_ink[NPROG], loc_flies;
static int W, H, nblades, nleaves, beam_now, last_out;

static GLuint build(const char *vs, const char *fs, int fx, char *err, int n) {
	GLuint p = glCreateProgram();
	const char *part[2] = {vs, fs};
	GLenum kind[2] = {GL_VERTEX_SHADER, GL_FRAGMENT_SHADER};
	for (int i = 0; i < 2; i++) {
		GLuint s = glCreateShader(kind[i]);
		const char *src[3] = {common, fx && i ? effects : "", part[i]};
		GLint ok;
		glShaderSource(s, 3, src, NULL);
		glCompileShader(s);
		glGetShaderiv(s, GL_COMPILE_STATUS, &ok);
		if (!ok) {
			glGetShaderInfoLog(s, n, NULL, err);
			return 0;
		}
		glAttachShader(p, s);
		glDeleteShader(s);
	}
	GLint ok;
	glLinkProgram(p);
	glGetProgramiv(p, GL_LINK_STATUS, &ok);
	if (!ok) {
		glGetProgramInfoLog(p, n, NULL, err);
		return 0;
	}
	static const char *names[] = {"base", "over", "hill", "ridge", "patches", "clouds", "nodes", "crown", "scene", "beams"};
	glUseProgram(p);
	for (int i = 0; i <= T_BEAMS; i++) glUniform1i(glGetUniformLocation(p, names[i]), i);
	glUniform2f(glGetUniformLocation(p, "size"), W, H);
	return p;
}

static void image(int t, GLenum internal, int w, int h, GLenum format, GLenum type, const void *data) {
	glActiveTexture(GL_TEXTURE0 + t);
	glBindTexture(GL_TEXTURE_2D, tex[t]);
	glTexImage2D(GL_TEXTURE_2D, 0, internal, w, h, 0, format, type, data);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MIN_FILTER, GL_NEAREST);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MAG_FILTER, GL_NEAREST);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_WRAP_S, GL_CLAMP_TO_EDGE);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_WRAP_T, GL_CLAMP_TO_EDGE);
}

static void floats(GLuint loc, int count, int stride, int offset) {
	glEnableVertexAttribArray(loc);
	glVertexAttribPointer(loc, count, GL_FLOAT, GL_FALSE, stride, (void *)(intptr_t)offset);
	glVertexAttribDivisor(loc, 1);
}

int gpu_init(int w, int h, char *err, int n) {
	W = w;
	H = h;
	const char *src[NPROG][2] = {{full_vs, hill_fs}, {limb_vs, limb_fs}, {dot_vs, flat_fs}, {leaf_vs, flat_fs}, {full_vs, close_fs}, {blade_vs, flat_fs}, {full_vs, over_fs}, {full_vs, beam_fs}, {full_vs, post_fs}};
	glGenTextures(NTEX, tex);
	glGenBuffers(NBUF, buf);
	glGenVertexArrays(NPROG, vao);
	for (int i = 0; i < NPROG; i++) {
		if (!(prog[i] = build(src[i][0], src[i][1], i >= P_BEAM, err, n))) return -1;
		loc_u[i] = glGetUniformLocation(prog[i], "U");
		loc_pal[i] = glGetUniformLocation(prog[i], "pal");
		loc_x[i] = glGetUniformLocation(prog[i], "X");
		loc_ink[i] = glGetUniformLocation(prog[i], "ink");
	}
	loc_flies = glGetUniformLocation(prog[P_POST], "flies");

	image(T_BASE, GL_RGBA8, W, H, GL_RGBA, GL_UNSIGNED_BYTE, NULL);
	image(T_OVER, GL_RGBA8, W, H, GL_RGBA, GL_UNSIGNED_BYTE, NULL);
	image(T_CROWN, GL_RGBA8, W, H, GL_RGBA, GL_UNSIGNED_BYTE, NULL);
	image(T_OUT, GL_RGBA8, W, H, GL_RGBA, GL_UNSIGNED_BYTE, NULL);
	image(T_POST, GL_RGBA8, W, H, GL_RGBA, GL_UNSIGNED_BYTE, NULL);
	image(T_BEAM0, GL_RGBA8, W / 2, H / 2, GL_RGBA, GL_UNSIGNED_BYTE, NULL);
	image(T_BEAM1, GL_RGBA8, W / 2, H / 2, GL_RGBA, GL_UNSIGNED_BYTE, NULL);
	last_out = T_OUT;
	glGenFramebuffers(1, &fbo_post);
	glGenFramebuffers(1, &fbo);
	glGenRenderbuffers(1, &depth);
	glBindRenderbuffer(GL_RENDERBUFFER, depth);
	glRenderbufferStorage(GL_RENDERBUFFER, GL_DEPTH_COMPONENT24, W, H);
	glBindFramebuffer(GL_FRAMEBUFFER, fbo);
	glFramebufferTexture2D(GL_FRAMEBUFFER, GL_COLOR_ATTACHMENT0, GL_TEXTURE_2D, tex[T_OUT], 0);
	glFramebufferRenderbuffer(GL_FRAMEBUFFER, GL_DEPTH_ATTACHMENT, GL_RENDERBUFFER, depth);
	GLenum st = glCheckFramebufferStatus(GL_FRAMEBUFFER);
	glBindFramebuffer(GL_FRAMEBUFFER, 0);
	if (st != GL_FRAMEBUFFER_COMPLETE) { snprintf(err, n, "framebuffer incomplete"); return -1; }

	glBindVertexArray(vao[P_LIMB]); // Limb in frame.go
	glBindBuffer(GL_ARRAY_BUFFER, buf[B_LIMB]);
	floats(0, 4, 32, 0);
	floats(1, 2, 32, 16);
	glEnableVertexAttribArray(2);
	glVertexAttribIPointer(2, 2, GL_INT, 32, (void *)24);
	glVertexAttribDivisor(2, 1);

	glGenVertexArrays(1, &vao_front);
	for (int i = 0; i < 2; i++) { // Dot
		glBindVertexArray(i ? vao_front : vao[P_DOT]);
		glBindBuffer(GL_ARRAY_BUFFER, buf[i ? B_FRONT : B_DOT]);
		glEnableVertexAttribArray(0);
		glVertexAttribIPointer(0, 2, GL_SHORT, 12, (void *)0);
		glEnableVertexAttribArray(1);
		glVertexAttribIPointer(1, 1, GL_INT, 12, (void *)4);
		glEnableVertexAttribArray(2);
		glVertexAttribPointer(2, 4, GL_UNSIGNED_BYTE, GL_TRUE, 12, (void *)8);
	}

	glBindVertexArray(vao[P_LEAF]); // LeafInfo, and one byte of growth
	glBindBuffer(GL_ARRAY_BUFFER, buf[B_LEAF]);
	floats(0, 4, 40, 0);
	floats(1, 4, 40, 16);
	floats(2, 2, 40, 32);
	glBindBuffer(GL_ARRAY_BUFFER, buf[B_GROWN]);
	glEnableVertexAttribArray(3);
	glVertexAttribIPointer(3, 1, GL_UNSIGNED_BYTE, 1, (void *)0);
	glVertexAttribDivisor(3, 1);

	glBindVertexArray(vao[P_BLADE]); // BladeInfo
	glBindBuffer(GL_ARRAY_BUFFER, buf[B_BLADE]);
	floats(0, 4, 44, 0);
	floats(1, 4, 44, 16);
	floats(2, 3, 44, 32);
	glBindVertexArray(0);
	nblades = nleaves = 0;
	GLenum e = glGetError();
	if (e) { snprintf(err, n, "OpenGL error 0x%x", e); return -1; }
	return 0;
}

static void fill(int b, const void *data, int bytes, GLenum use) {
	glBindBuffer(GL_ARRAY_BUFFER, buf[b]);
	glBufferData(GL_ARRAY_BUFFER, bytes, data, use);
}

void gpu_layout(const void *hill, const void *ridge, const void *blades, int n) {
	glPixelStorei(GL_UNPACK_ALIGNMENT, 4);
	image(T_HILL, GL_RGBA8UI, W, H, GL_RGBA_INTEGER, GL_UNSIGNED_BYTE, hill);
	image(T_RIDGE, GL_RG32I, W, 1, GL_RG_INTEGER, GL_INT, ridge);
	fill(B_BLADE, blades, n * 44, GL_STATIC_DRAW);
	nblades = n;
}

void gpu_leaves(const void *leaves, int n) {
	fill(B_LEAF, leaves, n * 40, GL_STATIC_DRAW);
	nleaves = n;
}

static void target(int t) {
	glBindFramebuffer(GL_FRAMEBUFFER, fbo_post);
	glFramebufferTexture2D(GL_FRAMEBUFFER, GL_COLOR_ATTACHMENT0, GL_TEXTURE_2D, tex[t], 0);
}

// Lays the effects over the finished scene.
static void post(const float *x, const void *ink, const float *flies, int nflies) {
	float in[12 * 4];
	for (int i = 0; i < 12 * 4; i++) in[i] = ((const uint8_t *)ink)[i] / 255.0f;
	glActiveTexture(GL_TEXTURE0 + T_OUT);
	glBindTexture(GL_TEXTURE_2D, tex[T_OUT]);
	if (x[2] > 0 || x[4] > 0) {
		glActiveTexture(GL_TEXTURE0 + T_BEAMS);
		glBindTexture(GL_TEXTURE_2D, tex[T_BEAM0 + beam_now]);
		beam_now ^= 1;
		target(T_BEAM0 + beam_now);
		glViewport(0, 0, W / 2, H / 2);
		glUseProgram(prog[P_BEAM]);
		glBindVertexArray(vao[P_BEAM]);
		glUniform1fv(loc_x[P_BEAM], 15, x);
		glDrawArrays(GL_TRIANGLES, 0, 3);
		glBindTexture(GL_TEXTURE_2D, tex[T_BEAM0 + beam_now]);
	}
	target(T_POST);
	glViewport(0, 0, W, H);
	glUseProgram(prog[P_POST]);
	glBindVertexArray(vao[P_POST]);
	glUniform1fv(loc_x[P_POST], 15, x);
	glUniform4fv(loc_ink[P_POST], 12, in);
	if (nflies) glUniform3fv(loc_flies, nflies, flies);
	glDrawArrays(GL_TRIANGLES, 0, 3);
}

void gpu_frame(const void *base, const void *over, int panel, const void *grown, const float *patches, int npatches,
	const float *clouds, int nclouds, const float *nodes, int nnodes, const void *limbs, int nlimbs,
	const void *dots, int ndots, const void *front, int nfront, const void *palette, const float *u,
	const float *x, const void *ink, const float *flies, int nflies) {
	glPixelStorei(GL_UNPACK_ALIGNMENT, 4);
	image(T_PATCH, GL_RGBA32F, npatches, 1, GL_RGBA, GL_FLOAT, patches);
	image(T_CLOUD, GL_R32F, nclouds, 1, GL_RED, GL_FLOAT, clouds);
	image(T_NODE, GL_RGBA32F, nnodes, 2, GL_RGBA, GL_FLOAT, nodes);
	glActiveTexture(GL_TEXTURE0 + T_BASE);
	glBindTexture(GL_TEXTURE_2D, tex[T_BASE]);
	if (base) glTexSubImage2D(GL_TEXTURE_2D, 0, 0, 0, W, H, GL_RGBA, GL_UNSIGNED_BYTE, base);
	if (over) {
		glActiveTexture(GL_TEXTURE0 + T_OVER);
		glBindTexture(GL_TEXTURE_2D, tex[T_OVER]);
		glTexSubImage2D(GL_TEXTURE_2D, 0, 0, 0, W, H, GL_RGBA, GL_UNSIGNED_BYTE, over);
	}
	glActiveTexture(GL_TEXTURE0 + T_HILL);
	glBindTexture(GL_TEXTURE_2D, tex[T_HILL]);
	glActiveTexture(GL_TEXTURE0 + T_RIDGE);
	glBindTexture(GL_TEXTURE_2D, tex[T_RIDGE]);
	if (grown) fill(B_GROWN, grown, nleaves, GL_DYNAMIC_DRAW);
	fill(B_LIMB, limbs, nlimbs * 32, GL_STREAM_DRAW);
	fill(B_DOT, dots, ndots * 12, GL_STREAM_DRAW);
	fill(B_FRONT, front, nfront * 12, GL_STREAM_DRAW);

	float pal[48 * 4];
	const uint8_t *pb = palette;
	for (int i = 0; i < 48 * 4; i++) pal[i] = pb[i] / 255.0f;
	for (int i = 0; i < 48; i++) pal[i * 4 + 3] = i < 20 ? HILL : i < 40 ? LEAF : TREE;
	for (int i = 0; i < P_BEAM; i++) {
		glUseProgram(prog[i]);
		glUniform1fv(loc_u[i], 24, u);
		glUniform4fv(loc_pal[i], 48, pal);
	}

	glBindFramebuffer(GL_FRAMEBUFFER, fbo);
	glViewport(0, 0, W, H);
	glDisable(GL_BLEND);
	glDisable(GL_DITHER);
	glDisable(GL_CULL_FACE);
	glDisable(GL_DEPTH_TEST);

	glUseProgram(prog[P_HILL]);
	glBindVertexArray(vao[P_HILL]);
	glDrawArrays(GL_TRIANGLES, 0, 3);

	glEnable(GL_DEPTH_TEST); // lower order in front
	glDepthFunc(GL_LEQUAL); // of equals the last wins, as on the CPU
	glDepthMask(GL_TRUE);
	glClear(GL_DEPTH_BUFFER_BIT);
	glUseProgram(prog[P_LIMB]);
	glBindVertexArray(vao[P_LIMB]);
	if (nlimbs) glDrawArraysInstanced(GL_TRIANGLE_STRIP, 0, 4, nlimbs);
	glUseProgram(prog[P_DOT]);
	glBindVertexArray(vao[P_DOT]);
	if (ndots) glDrawArrays(GL_POINTS, 0, ndots);
	glDisable(GL_DEPTH_TEST);

	glUseProgram(prog[P_LEAF]);
	glBindVertexArray(vao[P_LEAF]);
	if (nleaves) {
		glDrawArraysInstanced(GL_POINTS, 0, 4, nleaves);
		glActiveTexture(GL_TEXTURE0 + T_CROWN);
		glBindTexture(GL_TEXTURE_2D, tex[T_CROWN]);
		glCopyTexSubImage2D(GL_TEXTURE_2D, 0, 0, 0, 0, 0, W, H);
		glUseProgram(prog[P_CLOSE]);
		glBindVertexArray(vao[P_CLOSE]);
		glDrawArrays(GL_TRIANGLES, 0, 3);
	}
	glUseProgram(prog[P_BLADE]);
	glBindVertexArray(vao[P_BLADE]);
	if (nblades) glDrawArraysInstanced(GL_POINTS, 0, ((int)u[14] + 1) * PER, nblades);
	glUseProgram(prog[P_DOT]);
	glBindVertexArray(vao_front);
	if (nfront) glDrawArrays(GL_POINTS, 0, nfront);
	last_out = T_OUT;
	if (x) {
		post(x, ink, flies, nflies);
		last_out = T_POST;
	}
	if (panel) {
		glUseProgram(prog[P_OVER]);
		glBindVertexArray(vao[P_OVER]);
		glDrawArrays(GL_TRIANGLES, 0, 3);
	}
	glBindVertexArray(0);
	if (!x) {
		GLenum gone = GL_DEPTH_ATTACHMENT;
		glInvalidateFramebuffer(GL_FRAMEBUFFER, 1, &gone);
	}
	glBindFramebuffer(GL_FRAMEBUFFER, 0);
}

unsigned gpu_texture(void) { return tex[last_out]; }

void gpu_read(void *rgba) {
	if (last_out == T_POST) target(T_POST);
	else glBindFramebuffer(GL_FRAMEBUFFER, fbo);
	glPixelStorei(GL_PACK_ALIGNMENT, 4);
	glReadPixels(0, 0, W, H, GL_RGBA, GL_UNSIGNED_BYTE, rgba);
	for (int i = 0; i < W * H; i++) ((uint8_t *)rgba)[i * 4 + 3] = 255;
	glBindFramebuffer(GL_FRAMEBUFFER, 0);
}

void gpu_free(void) {
	for (int i = 0; i < NPROG; i++) if (prog[i]) glDeleteProgram(prog[i]);
	glDeleteTextures(NTEX, tex);
	glDeleteBuffers(NBUF, buf);
	glDeleteVertexArrays(NPROG, vao);
	glDeleteVertexArrays(1, &vao_front);
	glDeleteFramebuffers(1, &fbo);
	glDeleteFramebuffers(1, &fbo_post);
	glDeleteRenderbuffers(1, &depth);
	memset(prog, 0, sizeof prog);
}

static EGLDisplay odpy = EGL_NO_DISPLAY;
static EGLContext octx = EGL_NO_CONTEXT;
int gpu_offscreen_open(char *err, int n) {
	odpy = eglGetPlatformDisplay(EGL_PLATFORM_SURFACELESS_MESA, EGL_DEFAULT_DISPLAY, NULL);
	if (odpy == EGL_NO_DISPLAY || !eglInitialize(odpy, NULL, NULL)) { snprintf(err, n, "no off-screen EGL"); return -1; }
	eglBindAPI(EGL_OPENGL_ES_API);
	static const EGLint attr[] = {EGL_CONTEXT_CLIENT_VERSION, 3, EGL_NONE};
	octx = eglCreateContext(odpy, EGL_NO_CONFIG_KHR, EGL_NO_CONTEXT, attr);
	if (octx == EGL_NO_CONTEXT || !eglMakeCurrent(odpy, EGL_NO_SURFACE, EGL_NO_SURFACE, octx)) { snprintf(err, n, "no off-screen context"); return -1; }
	return 0;
}
void gpu_offscreen_close(void) {
	eglMakeCurrent(odpy, EGL_NO_SURFACE, EGL_NO_SURFACE, EGL_NO_CONTEXT);
	eglDestroyContext(odpy, octx);
	eglTerminate(odpy);
}
