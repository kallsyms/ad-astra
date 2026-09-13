/* RSX pitched-blit readback test. Original code, no game data or shaders. */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <malloc.h>
#include <unistd.h>
#include <rsx/rsx.h>
#include <sys/process.h>
SYS_PROCESS_PARAM(1001, 0x100000);
static gcmContextData *ctx;
static u32 reference = 1;
static void finish(void)
{
    u32 value = reference++;
    rsxSetWriteBackendLabel(ctx, 255, value);
    rsxFlushBuffer(ctx);
    vu32 *label = gcmGetLabelAddress(255);
    for (unsigned n = 0; *label != value; ++n) {
        if (n == 100000) exit(3);
        usleep(100);
    }
}
static u32 initial(unsigned x, unsigned y)
{
    return 0xff000000u | ((x * 3u & 255u) << 16) | ((y * 5u & 255u) << 8) | 0x59;
}
int main(void)
{
    FILE *log = fopen("/dev_hdd0/tmp/rsx_blit_pitch_repro.txt", "wb");
    if (!log) return 1;
    setvbuf(log, NULL, _IONBF, 0);
    fprintf(log, "RSX_BLIT_PITCH_REPRO version=2\n");
    void *host = memalign(1024 * 1024, 1024 * 1024);
    if (rsxInit(&ctx, 65536, 1024 * 1024, host)) return 2;
    u32 *source = rsxMemalign(4096, 64 * 64 * 4), source_offset;
    for (unsigned i = 0; i < 64 * 64; ++i) source[i] = 0xff20c070u;
    rsxAddressToOffset(source, &source_offset);
    for (unsigned test = 0; test < 3; ++test) {
        unsigned width = test ? 128 : 64, pitch = width * 4;
        u32 *dest = rsxMemalign(4096, pitch * 64), offset;
        u32 expected[128 * 64];
        for (unsigned y = 0; y < 64; ++y) for (unsigned x = 0; x < width; ++x)
            dest[y * width + x] = expected[y * width + x] = initial(x, y);
        rsxAddressToOffset(dest, &offset);
        if (test == 2) {
            /* First make an earlier GPU write that a later readback must retain. */
            rsxSetTransferImage(ctx, GCM_TRANSFER_LOCAL_TO_LOCAL,
                offset, pitch, 0, 0, source_offset, 256, 0, 0, 64, 16, 4);
            for (unsigned y = 0; y < 16; ++y) for (unsigned x = 0; x < 64; ++x)
                expected[y * width + x] = 0xff20c070u;
        }
        unsigned dx = test ? 32 : 0;
        rsxSetTransferImage(ctx, GCM_TRANSFER_LOCAL_TO_LOCAL,
            offset, pitch, dx, 8, source_offset, 256, 0, 0, 64, 32, 4);
        for (unsigned y = 8; y < 40; ++y) for (unsigned x = dx; x < dx + 64; ++x)
            expected[y * width + x] = 0xff20c070u;
        finish();
        unsigned copied_bad = 0, preserved_bad = 0;
        for (unsigned y = 0; y < 64; ++y) for (unsigned x = 0; x < width; ++x) {
            u32 actual = ((volatile u32 *)dest)[y * width + x];
            if (actual != expected[y * width + x]) {
                if (x >= dx && x < dx + 64 && y >= 8 && y < 40) ++copied_bad;
                else ++preserved_bad;
            }
        }
        fprintf(log, "case=%u copied_bad=%u preserved_bad=%u total=%u\n",
            test, copied_bad, preserved_bad, width * 64);
        char name[128];
        snprintf(name, sizeof(name), "/dev_hdd0/tmp/rsx_blit_pitch_case%u.argb", test);
        FILE *pixels = fopen(name, "wb");
        if (pixels) { fwrite(dest, 4, width * 64, pixels); fclose(pixels); }
    }
    /* Atlas layout observed in Destiny, using solid synthetic tiles. */
    const unsigned rects[][4] = {
        {0,0,192,96}, {192,0,192,48}, {192,48,128,64}, {320,48,128,64},
        {384,0,96,48}, {0,128,192,96}, {192,128,128,64}
    };
    u32 *atlas = rsxMemalign(4096, 2048 * 256), atlas_offset;
    u32 *expected = malloc(2048 * 256);
    for (unsigned i=0; i<512*256; ++i) atlas[i]=expected[i]=0xff354759u;
    rsxAddressToOffset(atlas, &atlas_offset);
    for (unsigned n=0; n<sizeof(rects)/sizeof(rects[0]); ++n) {
        unsigned x=rects[n][0],y=rects[n][1],w=rects[n][2],h=rects[n][3];
        u32 color=0xff000000u|((n+1)*0x10203u), source_offset;
        u32 *tile=rsxMemalign(4096,w*h*4);
        for(unsigned i=0;i<w*h;++i) tile[i]=color;
        rsxAddressToOffset(tile,&source_offset);
        rsxSetTransferImage(ctx,GCM_TRANSFER_LOCAL_TO_LOCAL,atlas_offset,2048,x,y,
            source_offset,w*4,0,0,w,h,4);
        for(unsigned iy=0;iy<h;++iy)for(unsigned ix=0;ix<w;++ix)
            expected[(y+iy)*512+x+ix]=color;
    }
    finish();
    unsigned bad=0;
    for(unsigned i=0;i<512*256;++i) if(((volatile u32*)atlas)[i]!=expected[i])++bad;
    fprintf(log,"atlas bad=%u total=%u\n",bad,512*256);
    for(unsigned n=0;n<sizeof(rects)/sizeof(rects[0]);++n) {
        unsigned x=rects[n][0],y=rects[n][1],w=rects[n][2],h=rects[n][3],bad=0;
        for(unsigned iy=0;iy<h;++iy)for(unsigned ix=0;ix<w;++ix)
            if(atlas[(y+iy)*512+x+ix]!=expected[(y+iy)*512+x+ix])++bad;
        fprintf(log,"tile=%u bad=%u total=%u\n",n,bad,w*h);
    }
    FILE *pixels=fopen("/dev_hdd0/tmp/rsx_blit_pitch_atlas.argb","wb");
    if(pixels){fwrite(atlas,4,512*256,pixels);fclose(pixels);}
    free(expected);
    fprintf(log, "END\n");
    fclose(log);
    return 0;
}
