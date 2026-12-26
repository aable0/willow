#define _GNU_SOURCE
#include <errno.h>
#include <poll.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <wayland-client.h>
#include <wayland-egl.h>
#include <EGL/egl.h>
#include <EGL/eglext.h>
#include <GLES2/gl2.h>
#define namespace namespace_
#include "layer-shell-client.h"
#undef namespace
#include "viewporter-client.h"
#include "fractional-scale-client.h"
#include "cursor-shape-client.h"
#include "shim.h"

static struct wl_display *dpy;
static struct wl_registry *registry;
static struct wl_compositor *compositor;
static struct wl_seat *seat;
static struct wl_pointer *pointer;
static struct wl_keyboard *keyboard;
static struct wl_surface *surface;
static struct zwlr_layer_shell_v1 *layer_shell;
static struct zwlr_layer_surface_v1 *layer_surface;
static struct wp_viewporter *viewporter;
static struct wp_viewport *viewport;
static struct wp_fractional_scale_manager_v1 *frac_mgr;
static struct wp_fractional_scale_v1 *frac;
static struct wp_cursor_shape_manager_v1 *cursor_mgr;
static struct wp_cursor_shape_device_v1 *cursor_dev;
static struct wl_callback *frame_cb;
static struct wl_egl_window *egl_window;
static EGLDisplay egl_dpy = EGL_NO_DISPLAY;
static EGLContext egl_ctx = EGL_NO_CONTEXT;
static EGLSurface egl_surf = EGL_NO_SURFACE;
static EGLConfig egl_cfg;
static GLuint tex, prog;
static GLint u_scale, u_look;
static int screen;
static int tex_w, tex_h;
static int logical_w, logical_h, scale120 = 120;
static int configured, closed, resized;

#define QCAP 256
static pt_event queue[QCAP];
static int qhead, qlen;
static double px, py;

static void push(pt_event e) {
	if (qlen == QCAP) return;
	queue[(qhead + qlen++) % QCAP] = e;
}

static int phys(int v) { return (v * scale120 + 60) / 120; }

// --- pointer
static void p_move(wl_fixed_t x, wl_fixed_t y) {
	px = wl_fixed_to_double(x) * scale120 / 120.0;
	py = wl_fixed_to_double(y) * scale120 / 120.0;
	// Merge runs of motion so a fast mouse cannot fill the queue.
	if (qlen > 0) {
		pt_event *last = &queue[(qhead + qlen - 1) % QCAP];
		if (last->type == EV_MOTION) { last->x = px; last->y = py; return; }
	}
	push((pt_event){.type = EV_MOTION, .x = px, .y = py});
}
static void p_enter(void *d, struct wl_pointer *p, uint32_t serial, struct wl_surface *s, wl_fixed_t x, wl_fixed_t y) {
	if (cursor_dev) wp_cursor_shape_device_v1_set_shape(cursor_dev, serial, WP_CURSOR_SHAPE_DEVICE_V1_SHAPE_DEFAULT);
	push((pt_event){.type = EV_LEAVE}); // forget the old position: no false sweep
	p_move(x, y);
}
static void p_leave(void *d, struct wl_pointer *p, uint32_t serial, struct wl_surface *s) {
	push((pt_event){.type = EV_LEAVE});
}
static void p_motion(void *d, struct wl_pointer *p, uint32_t t, wl_fixed_t x, wl_fixed_t y) { p_move(x, y); }
static void p_button(void *d, struct wl_pointer *p, uint32_t serial, uint32_t t, uint32_t b, uint32_t st) {
	push((pt_event){.type = EV_BUTTON, .x = px, .y = py, .button = (int)b, .pressed = st == WL_POINTER_BUTTON_STATE_PRESSED});
}
static void p_axis(void *d, struct wl_pointer *p, uint32_t t, uint32_t a, wl_fixed_t v) {}
static void p_frame(void *d, struct wl_pointer *p) {}
static void p_axis_source(void *d, struct wl_pointer *p, uint32_t s) {}
static void p_axis_stop(void *d, struct wl_pointer *p, uint32_t t, uint32_t a) {}
static void p_axis_discrete(void *d, struct wl_pointer *p, uint32_t a, int32_t v) {}
static const struct wl_pointer_listener pointer_listener = {
	.enter = p_enter, .leave = p_leave, .motion = p_motion, .button = p_button, .axis = p_axis,
	.frame = p_frame, .axis_source = p_axis_source, .axis_stop = p_axis_stop, .axis_discrete = p_axis_discrete,
};

// --- keyboard (only focused in front mode)
static void k_keymap(void *d, struct wl_keyboard *k, uint32_t f, int32_t fd, uint32_t sz) { close(fd); }
static void k_enter(void *d, struct wl_keyboard *k, uint32_t s, struct wl_surface *sf, struct wl_array *keys) {}
static void k_leave(void *d, struct wl_keyboard *k, uint32_t s, struct wl_surface *sf) {}
static void k_key(void *d, struct wl_keyboard *k, uint32_t s, uint32_t t, uint32_t key, uint32_t st) {
	push((pt_event){.type = EV_KEY, .button = (int)key, .pressed = st == WL_KEYBOARD_KEY_STATE_PRESSED});
}
static void k_mods(void *d, struct wl_keyboard *k, uint32_t s, uint32_t a, uint32_t b, uint32_t c, uint32_t g) {}
static void k_repeat(void *d, struct wl_keyboard *k, int32_t r, int32_t dl) {}
static const struct wl_keyboard_listener keyboard_listener = {
	.keymap = k_keymap, .enter = k_enter, .leave = k_leave, .key = k_key, .modifiers = k_mods, .repeat_info = k_repeat,
};

static void seat_caps(void *d, struct wl_seat *s, uint32_t caps) {
	if ((caps & WL_SEAT_CAPABILITY_POINTER) && !pointer) {
		pointer = wl_seat_get_pointer(s);
		wl_pointer_add_listener(pointer, &pointer_listener, NULL);
		if (cursor_mgr) cursor_dev = wp_cursor_shape_manager_v1_get_pointer(cursor_mgr, pointer);
	} else if (!(caps & WL_SEAT_CAPABILITY_POINTER) && pointer) {
		if (cursor_dev) { wp_cursor_shape_device_v1_destroy(cursor_dev); cursor_dev = NULL; }
		wl_pointer_destroy(pointer);
		pointer = NULL;
	}
	if ((caps & WL_SEAT_CAPABILITY_KEYBOARD) && !keyboard) {
		keyboard = wl_seat_get_keyboard(s);
		wl_keyboard_add_listener(keyboard, &keyboard_listener, NULL);
	} else if (!(caps & WL_SEAT_CAPABILITY_KEYBOARD) && keyboard) {
		wl_keyboard_destroy(keyboard);
		keyboard = NULL;
	}
}
static void seat_name(void *d, struct wl_seat *s, const char *n) {}
static const struct wl_seat_listener seat_listener = {.capabilities = seat_caps, .name = seat_name};

// --- registry
static uint32_t min_u(uint32_t a, uint32_t b) { return a < b ? a : b; }
static void reg_global(void *d, struct wl_registry *r, uint32_t name, const char *i, uint32_t v) {
	if (!strcmp(i, wl_compositor_interface.name))
		compositor = wl_registry_bind(r, name, &wl_compositor_interface, min_u(v, 4));
	else if (!strcmp(i, wl_seat_interface.name) && !seat)
		seat = wl_registry_bind(r, name, &wl_seat_interface, min_u(v, 5));
	else if (!strcmp(i, zwlr_layer_shell_v1_interface.name))
		layer_shell = wl_registry_bind(r, name, &zwlr_layer_shell_v1_interface, min_u(v, 4));
	else if (!strcmp(i, wp_viewporter_interface.name))
		viewporter = wl_registry_bind(r, name, &wp_viewporter_interface, 1);
	else if (!strcmp(i, wp_fractional_scale_manager_v1_interface.name))
		frac_mgr = wl_registry_bind(r, name, &wp_fractional_scale_manager_v1_interface, 1);
	else if (!strcmp(i, wp_cursor_shape_manager_v1_interface.name))
		cursor_mgr = wl_registry_bind(r, name, &wp_cursor_shape_manager_v1_interface, 1);
}
static void reg_remove(void *d, struct wl_registry *r, uint32_t name) {}
static const struct wl_registry_listener registry_listener = {.global = reg_global, .global_remove = reg_remove};

// --- surface
static void ls_configure(void *d, struct zwlr_layer_surface_v1 *ls, uint32_t serial, uint32_t w, uint32_t h) {
	zwlr_layer_surface_v1_ack_configure(ls, serial);
	if ((int)w != logical_w || (int)h != logical_h) resized = 1;
	logical_w = w;
	logical_h = h;
	configured = w > 0 && h > 0;
}
static void ls_closed(void *d, struct zwlr_layer_surface_v1 *ls) { closed = 1; }
static const struct zwlr_layer_surface_v1_listener ls_listener = {.configure = ls_configure, .closed = ls_closed};

static void frac_scale(void *d, struct wp_fractional_scale_v1 *f, uint32_t s) {
	if ((int)s != scale120) resized = 1;
	scale120 = s;
}
static const struct wp_fractional_scale_v1_listener frac_listener = {.preferred_scale = frac_scale};

static void frame_done(void *d, struct wl_callback *cb, uint32_t t) {
	wl_callback_destroy(cb);
	if (cb == frame_cb) frame_cb = NULL;
}
static const struct wl_callback_listener frame_listener = {.done = frame_done};

static const char *vs_src =
	"attribute vec2 p; uniform vec2 s; varying vec2 uv;"
	"void main(){ uv = p * s; gl_Position = vec4(p.x*2.0-1.0, 1.0-p.y*2.0, 0.0, 1.0); }";
static const char *fs_src =
	"precision highp float; varying vec2 uv; uniform sampler2D t;"
	"uniform vec4 look;" // which screen to imitate, canvas size, size of a screen pixel in a canvas pixel
	"void main(){"
	" vec3 c = texture2D(t, uv).rgb;"
	" vec2 in_px = fract(uv * look.yz);"
	" if (look.x > 1.5) c *= min(1.0, 0.72 + 0.38 * sin(3.14159 * in_px.y));" // scan lines
	" else if (look.x > 0.5) { vec2 gap = step(vec2(1.0 - look.w), in_px); c *= 1.0 - 0.17 * max(gap.x, gap.y); }" // a grid
	" gl_FragColor = vec4(c, 1.0); }";

static int gl_init(char *err, int n) {
	GLuint sh[2] = {glCreateShader(GL_VERTEX_SHADER), glCreateShader(GL_FRAGMENT_SHADER)};
	const char *src[2] = {vs_src, fs_src};
	prog = glCreateProgram();
	for (int i = 0; i < 2; i++) {
		GLint ok;
		glShaderSource(sh[i], 1, &src[i], NULL);
		glCompileShader(sh[i]);
		glGetShaderiv(sh[i], GL_COMPILE_STATUS, &ok);
		if (!ok) { snprintf(err, n, "shader compile failed"); return -1; }
		glAttachShader(prog, sh[i]);
	}
	glBindAttribLocation(prog, 0, "p");
	glLinkProgram(prog);
	glUseProgram(prog);
	u_scale = glGetUniformLocation(prog, "s");
	u_look = glGetUniformLocation(prog, "look");
	static const GLfloat quad[] = {0, 0, 1, 0, 0, 1, 1, 1};
	GLuint vbo;
	glGenBuffers(1, &vbo);
	glBindBuffer(GL_ARRAY_BUFFER, vbo);
	glBufferData(GL_ARRAY_BUFFER, sizeof quad, quad, GL_STATIC_DRAW);
	glVertexAttribPointer(0, 2, GL_FLOAT, GL_FALSE, 0, 0);
	glEnableVertexAttribArray(0);
	glGenTextures(1, &tex);
	glBindTexture(GL_TEXTURE_2D, tex);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MIN_FILTER, GL_NEAREST);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MAG_FILTER, GL_NEAREST);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_WRAP_S, GL_CLAMP_TO_EDGE);
	glTexParameteri(GL_TEXTURE_2D, GL_TEXTURE_WRAP_T, GL_CLAMP_TO_EDGE);
	glDisable(GL_BLEND);
	glDisable(GL_DITHER);
	return 0;
}

int pt_open(char *err, int n) {
	dpy = wl_display_connect(NULL);
	if (!dpy) { snprintf(err, n, "cannot connect to Wayland"); return -1; }
	registry = wl_display_get_registry(dpy);
	wl_registry_add_listener(registry, &registry_listener, NULL);
	wl_display_roundtrip(dpy);
	if (!compositor) { snprintf(err, n, "no wl_compositor"); return -1; }
	if (!layer_shell) { snprintf(err, n, "this desktop does not support layer-shell wallpapers"); return -1; }
	if (seat) wl_seat_add_listener(seat, &seat_listener, NULL);

	egl_dpy = eglGetPlatformDisplay(EGL_PLATFORM_WAYLAND_KHR, dpy, NULL);
	if (egl_dpy == EGL_NO_DISPLAY || !eglInitialize(egl_dpy, NULL, NULL)) { snprintf(err, n, "EGL init failed"); return -1; }
	eglBindAPI(EGL_OPENGL_ES_API);
	static const EGLint cfg_attr[] = {EGL_SURFACE_TYPE, EGL_WINDOW_BIT, EGL_RENDERABLE_TYPE, EGL_OPENGL_ES2_BIT,
		EGL_RED_SIZE, 8, EGL_GREEN_SIZE, 8, EGL_BLUE_SIZE, 8, EGL_ALPHA_SIZE, 0, EGL_NONE};
	static const EGLint ctx3[] = {EGL_CONTEXT_CLIENT_VERSION, 3, EGL_NONE}; // for the shaders in package gpu
	static const EGLint ctx2[] = {EGL_CONTEXT_CLIENT_VERSION, 2, EGL_NONE}; // enough to show a CPU picture
	EGLint count;
	if (!eglChooseConfig(egl_dpy, cfg_attr, &egl_cfg, 1, &count) || !count) { snprintf(err, n, "no EGL config"); return -1; }
	egl_ctx = eglCreateContext(egl_dpy, egl_cfg, EGL_NO_CONTEXT, ctx3);
	if (egl_ctx == EGL_NO_CONTEXT) egl_ctx = eglCreateContext(egl_dpy, egl_cfg, EGL_NO_CONTEXT, ctx2);
	if (egl_ctx == EGL_NO_CONTEXT) { snprintf(err, n, "no EGL context"); return -1; }

	surface = wl_compositor_create_surface(compositor);
	if (viewporter && frac_mgr) {
		viewport = wp_viewporter_get_viewport(viewporter, surface);
		frac = wp_fractional_scale_manager_v1_get_fractional_scale(frac_mgr, surface);
		wp_fractional_scale_v1_add_listener(frac, &frac_listener, NULL);
	}
	layer_surface = zwlr_layer_shell_v1_get_layer_surface(layer_shell, surface, NULL,
		ZWLR_LAYER_SHELL_V1_LAYER_BACKGROUND, "willow");
	zwlr_layer_surface_v1_set_size(layer_surface, 0, 0);
	zwlr_layer_surface_v1_set_anchor(layer_surface, ZWLR_LAYER_SURFACE_V1_ANCHOR_TOP | ZWLR_LAYER_SURFACE_V1_ANCHOR_BOTTOM |
		ZWLR_LAYER_SURFACE_V1_ANCHOR_LEFT | ZWLR_LAYER_SURFACE_V1_ANCHOR_RIGHT);
	zwlr_layer_surface_v1_set_exclusive_zone(layer_surface, -1);
	zwlr_layer_surface_v1_add_listener(layer_surface, &ls_listener, NULL);
	wl_surface_commit(surface);
	while (!configured && !closed)
		if (wl_display_roundtrip(dpy) < 0) { snprintf(err, n, "Wayland error during setup"); return -1; }
	if (closed) { snprintf(err, n, "the desktop closed the surface"); return -1; }

	egl_window = wl_egl_window_create(surface, phys(logical_w), phys(logical_h));
	egl_surf = eglCreatePlatformWindowSurface(egl_dpy, egl_cfg, egl_window, NULL);
	if (egl_surf == EGL_NO_SURFACE || !eglMakeCurrent(egl_dpy, egl_surf, egl_surf, egl_ctx)) { snprintf(err, n, "EGL surface failed"); return -1; }
	eglSwapInterval(egl_dpy, 0); // pacing comes from frame callbacks, so a covered surface never blocks
	resized = 1;
	return gl_init(err, n);
}

int pt_fd(void) { return wl_display_get_fd(dpy); }

int pt_pump(int timeout_ms, int wake_fd) {
	while (wl_display_prepare_read(dpy) != 0) {
		// EGL may already have read our events. Once any are handled the caller
		// has news, so it must not sleep.
		int n = wl_display_dispatch_pending(dpy);
		if (n < 0) return -1;
		if (n > 0) timeout_ms = 0;
	}
	wl_display_flush(dpy);
	struct pollfd fds[2] = {{wl_display_get_fd(dpy), POLLIN, 0}, {wake_fd, POLLIN, 0}};
	int r = poll(fds, wake_fd >= 0 ? 2 : 1, timeout_ms);
	if (r > 0 && (fds[0].revents & (POLLIN | POLLERR | POLLHUP))) {
		if (wl_display_read_events(dpy) < 0) return -1;
	} else {
		wl_display_cancel_read(dpy);
	}
	if (wl_display_dispatch_pending(dpy) < 0) return -1;
	return closed ? 1 : 0;
}

int pt_next_event(pt_event *out) {
	if (!qlen) return 0;
	*out = queue[qhead];
	qhead = (qhead + 1) % QCAP;
	qlen--;
	return 1;
}

void pt_set_screen(int kind) { screen = kind; }
int pt_can_draw(void) { return configured && !closed && !frame_cb; }
void pt_size(int *w, int *h) { *w = phys(logical_w); *h = phys(logical_h); }

// Shows a ready texture, or uploads rgba into our own when texture is 0.
static int render(GLuint texture, const void *rgba, int w, int h, int scale) {
	int pw = phys(logical_w), ph = phys(logical_h);
	if (resized) {
		wl_egl_window_resize(egl_window, pw, ph, 0, 0);
		if (viewport) wp_viewport_set_destination(viewport, logical_w, logical_h);
		struct wl_region *rg = wl_compositor_create_region(compositor);
		wl_region_add(rg, 0, 0, logical_w, logical_h);
		wl_surface_set_opaque_region(surface, rg);
		wl_region_destroy(rg);
		resized = 0;
	}
	glViewport(0, 0, pw, ph);
	glBindFramebuffer(GL_FRAMEBUFFER, 0);
	glUseProgram(prog);
	glActiveTexture(GL_TEXTURE0);
	glBindTexture(GL_TEXTURE_2D, texture ? texture : tex);
	glPixelStorei(GL_UNPACK_ALIGNMENT, 4);
	if (texture) {
		// nothing to upload
	} else if (w != tex_w || h != tex_h) {
		glTexImage2D(GL_TEXTURE_2D, 0, GL_RGBA, w, h, 0, GL_RGBA, GL_UNSIGNED_BYTE, rgba);
		tex_w = w;
		tex_h = h;
	} else {
		glTexSubImage2D(GL_TEXTURE_2D, 0, 0, 0, w, h, GL_RGBA, GL_UNSIGNED_BYTE, rgba);
	}
	glUniform2f(u_scale, (float)pw / (w * scale), (float)ph / (h * scale));
	glUniform4f(u_look, scale > 2 ? screen : 0, w, h, 1.0f / scale);
	glDrawArrays(GL_TRIANGLE_STRIP, 0, 4);
	return 0;
}

// Test helper: draws, then reads one physical pixel (y down) before showing it.
uint32_t pt_probe(unsigned texture, const void *rgba, int w, int h, int scale, int x, int y) {
	uint32_t v = 0;
	render(texture, rgba, w, h, scale);
	glReadPixels(x, phys(logical_h) - 1 - y, 1, 1, GL_RGBA, GL_UNSIGNED_BYTE, &v);
	return v;
}

int pt_draw(unsigned texture, const void *rgba, int w, int h, int scale) {
	render(texture, rgba, w, h, scale);
	frame_cb = wl_surface_frame(surface);
	wl_callback_add_listener(frame_cb, &frame_listener, NULL);
	return eglSwapBuffers(egl_dpy, egl_surf) ? 0 : -1;
}

void pt_set_front(int front) {
	if (zwlr_layer_surface_v1_get_version(layer_surface) >= 2)
		zwlr_layer_surface_v1_set_layer(layer_surface, front ? ZWLR_LAYER_SHELL_V1_LAYER_OVERLAY : ZWLR_LAYER_SHELL_V1_LAYER_BACKGROUND);
	zwlr_layer_surface_v1_set_keyboard_interactivity(layer_surface, front ? 1 : 0);
	wl_surface_commit(surface);
	// The pending callback may belong to a covered surface; allow a draw at once.
	if (frame_cb) { wl_callback_destroy(frame_cb); frame_cb = NULL; }
	wl_display_flush(dpy);
}

void pt_close(void) {
	if (!dpy) return;
	if (egl_dpy != EGL_NO_DISPLAY) {
		eglMakeCurrent(egl_dpy, EGL_NO_SURFACE, EGL_NO_SURFACE, EGL_NO_CONTEXT);
		if (egl_surf != EGL_NO_SURFACE) eglDestroySurface(egl_dpy, egl_surf);
		if (egl_window) wl_egl_window_destroy(egl_window);
		if (egl_ctx != EGL_NO_CONTEXT) eglDestroyContext(egl_dpy, egl_ctx);
	}
	if (layer_surface) zwlr_layer_surface_v1_destroy(layer_surface);
	if (surface) wl_surface_destroy(surface);
	wl_display_roundtrip(dpy);
	if (egl_dpy != EGL_NO_DISPLAY) eglTerminate(egl_dpy);
	wl_display_disconnect(dpy);
	dpy = NULL; // and everything that belonged to it, so it can be opened again
	registry = NULL;
	compositor = NULL;
	seat = NULL;
	pointer = NULL;
	keyboard = NULL;
	surface = NULL;
	layer_shell = NULL;
	layer_surface = NULL;
	viewporter = NULL;
	viewport = NULL;
	frac_mgr = NULL;
	frac = NULL;
	cursor_mgr = NULL;
	cursor_dev = NULL;
	frame_cb = NULL;
	egl_window = NULL;
	tex = prog = 0;
	tex_w = tex_h = 0;
}
