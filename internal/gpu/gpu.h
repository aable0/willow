#ifndef WILLOW_GPU_H
#define WILLOW_GPU_H
#include <stdint.h>

// Needs a current OpenGL ES 3 context on the calling thread.
int gpu_init(int w, int h, char *err, int n);
void gpu_layout(const void *hill, const void *ridge, const void *blades, int nblades);
void gpu_leaves(const void *leaves, int nleaves);
// base and grown may be NULL when unchanged, over when nothing is on top.
void gpu_frame(const void *base, const void *over, int panel, const void *grown, const float *patches, int npatches,
	const float *clouds, int nclouds, const float *nodes, int nnodes, const void *limbs, int nlimbs,
	const void *dots, int ndots, const void *front, int nfront, const void *palette, const float *u,
	const float *x, const void *ink, const float *flies, int nflies); // x is NULL without effects
unsigned gpu_texture(void);
void gpu_read(void *rgba);
void gpu_free(void);

int gpu_offscreen_open(char *err, int n);
void gpu_offscreen_close(void);
#endif
