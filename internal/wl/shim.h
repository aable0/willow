#ifndef WILLOW_SHIM_H
#define WILLOW_SHIM_H
#include <stdint.h>

enum { EV_MOTION = 1, EV_LEAVE, EV_BUTTON, EV_KEY };

typedef struct {
	int type;
	double x, y; // physical pixels
	int button;  // linux button code
	int pressed;
} pt_event;

int pt_open(char *err, int errlen);
void pt_close(void);
int pt_fd(void);
// Waits up to timeout_ms for Wayland traffic or wake_fd, then dispatches.
// Returns 0 if fine, -1 if the connection is gone, 1 if the surface was closed.
int pt_pump(int timeout_ms, int wake_fd);
int pt_next_event(pt_event *out);
int pt_can_draw(void); // configured, and the compositor asked for a frame
void pt_size(int *w, int *h);
void pt_set_screen(int kind); // 0 plain pixels, 1 a grid between them, 2 scan lines
int pt_draw(unsigned texture, const void *rgba, int w, int h, int scale);
uint32_t pt_probe(unsigned texture, const void *rgba, int w, int h, int scale, int x, int y);
void pt_set_front(int front);
#endif
