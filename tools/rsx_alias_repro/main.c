/* Standalone RSX overlapping-surface coherency probe. No game resources. */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <malloc.h>
#include <unistd.h>
#include <rsx/rsx.h>
#include <sys/process.h>
#include "shaders.h"
SYS_PROCESS_PARAM(1001, 0x100000);
#define W 128
#define H 64
#define PITCH (W*4)
#define RED 0xffff0000u
#define BLUE 0xff0000ffu
#define GREEN 0xff00ff00u
static gcmContextData *ctx;
static u32 depth_offset, fp_offset, vertices_offset, ref=1;
static rsxVertexProgram *vp;
static rsxFragmentProgram *fp;
static void *vp_code;
static void finish(void)
{
    const u32 value=ref++;
    rsxSetWriteBackendLabel(ctx,255,value);
    rsxFlushBuffer(ctx);
    vu32 *label=gcmGetLabelAddress(255);
    for(unsigned attempt=0;*label!=value;attempt++) {
        if(attempt==100000) { printf("GPU completion timeout\n"); exit(3); }
        usleep(100);
    }
}
static void target(u32 offset, u16 width, u16 height)
{
    gcmSurface s; memset(&s,0,sizeof(s));
    s.colorFormat=GCM_SURFACE_A8R8G8B8; s.colorTarget=GCM_SURFACE_TARGET_0;
    for(int i=0;i<4;i++) { s.colorLocation[i]=GCM_LOCATION_RSX; s.colorPitch[i]=64; }
    s.colorOffset[0]=offset; s.colorPitch[0]=PITCH;
    s.depthFormat=GCM_SURFACE_ZETA_Z24S8; s.depthLocation=GCM_LOCATION_RSX;
    s.depthOffset=depth_offset; s.depthPitch=PITCH;
    s.type=GCM_SURFACE_TYPE_LINEAR; s.antiAlias=GCM_SURFACE_CENTER_1;
    s.width=width; s.height=height;
    rsxSetSurface(ctx,&s);
    float scale[4]={width*.5f,height*-.5f,.5f,0};
    float origin[4]={width*.5f,height*.5f,.5f,0};
    rsxSetViewport(ctx,0,0,width,height,0,1,scale,origin);
    rsxSetScissor(ctx,0,0,width,height);
    rsxSetColorMask(ctx,GCM_COLOR_MASK_A|GCM_COLOR_MASK_R|GCM_COLOR_MASK_G|GCM_COLOR_MASK_B);
    rsxSetDepthTestEnable(ctx,GCM_FALSE); rsxSetDepthWriteEnable(ctx,GCM_FALSE);
    rsxSetBlendEnable(ctx,GCM_FALSE); rsxSetCullFaceEnable(ctx,GCM_FALSE);
}
static void clear(u32 offset,u16 width,u16 height,u32 color)
{
    target(offset,width,height); rsxSetClearColor(ctx,color);
    rsxClearSurface(ctx,GCM_CLEAR_A|GCM_CLEAR_R|GCM_CLEAR_G|GCM_CLEAR_B);
}
static void sample(u32 source,u32 dest)
{
    target(dest,W,H);
    gcmTexture t; memset(&t,0,sizeof(t));
    t.format=GCM_TEXTURE_FORMAT_A8R8G8B8|GCM_TEXTURE_FORMAT_LIN;
    t.mipmap=1; t.dimension=GCM_TEXTURE_DIMS_2D; t.width=W; t.height=H; t.depth=1;
    t.location=GCM_LOCATION_RSX; t.pitch=PITCH; t.offset=source;
    t.remap=0xAAE4;
    rsxInvalidateTextureCache(ctx,GCM_INVALIDATE_TEXTURE);
    rsxLoadTexture(ctx,0,&t);
    rsxTextureControl(ctx,0,GCM_TRUE,0,0,GCM_TEXTURE_MAX_ANISO_1);
    rsxTextureFilter(ctx,0,0,GCM_TEXTURE_NEAREST,GCM_TEXTURE_NEAREST,GCM_TEXTURE_CONVOLUTION_QUINCUNX);
    rsxTextureWrapMode(ctx,0,GCM_TEXTURE_CLAMP_TO_EDGE,GCM_TEXTURE_CLAMP_TO_EDGE,GCM_TEXTURE_CLAMP_TO_EDGE,0,GCM_TEXTURE_ZFUNC_LESS,0);
    rsxLoadVertexProgram(ctx,vp,vp_code);
    rsxLoadFragmentProgramLocation(ctx,fp,fp_offset,GCM_LOCATION_RSX);
    rsxBindVertexArrayAttrib(ctx,GCM_VERTEX_ATTRIB_POS,0,vertices_offset,24,4,GCM_VERTEX_DATA_TYPE_F32,GCM_LOCATION_RSX);
    rsxBindVertexArrayAttrib(ctx,GCM_VERTEX_ATTRIB_TEX0,0,vertices_offset+16,24,2,GCM_VERTEX_DATA_TYPE_F32,GCM_LOCATION_RSX);
    rsxDrawVertexArray(ctx,GCM_TYPE_TRIANGLES,0,6);
    finish();
}
int main(void)
{
    FILE *log=fopen("/dev_hdd0/tmp/rsx_alias_repro.txt","wb");
    if(!log) return 1;
    setvbuf(log,NULL,_IONBF,0); fprintf(log,"RSX_ALIAS_REPRO version=4\n");
    void *host=memalign(1024*1024,1024*1024);
    if(rsxInit(&ctx,65536,1024*1024,host)) return 2;
    u32 *depth=rsxMemalign(4096,PITCH*H); rsxAddressToOffset(depth,&depth_offset);
    vp=(rsxVertexProgram*)vertex_program; fp=(rsxFragmentProgram*)fragment_program;
    u32 size; void *code; rsxVertexProgramGetUCode(vp,&vp_code,&size);
    rsxFragmentProgramGetUCode(fp,&code,&size);
    void *fragment=rsxMemalign(256,size); memcpy(fragment,code,size); rsxAddressToOffset(fragment,&fp_offset);
    const float v[]={-1,1,0,1,0,0, -1,-1,0,1,0,1, 1,1,0,1,1,0,
                     1,1,0,1,1,0, -1,-1,0,1,0,1, 1,-1,0,1,1,1};
    void *vertices=rsxMemalign(128,sizeof(v)); memcpy(vertices,v,sizeof(v)); rsxAddressToOffset(vertices,&vertices_offset);
    for(int mode=0;mode<4;mode++) {
        u32 *memory=rsxMemalign(4096,PITCH*H), *output=rsxMemalign(4096,PITCH*H);
        u32 base,out; rsxAddressToOffset(memory,&base); rsxAddressToOffset(output,&out);
        for(int i=0;i<W*H;i++) {memory[i]=RED; output[i]=0;}
        fprintf(log,"CASE %d base=%08x output=%08x\n",mode,base,out);
        /* B straddles a 4KiB boundary. A ends exactly at that boundary. */
        clear(base+42*PITCH,120,8,RED); finish();
        clear(base,W,48,BLUE); finish();
        if(mode==1) { /* Change B's last validation sample, outside A. */
            memory[49*W+118]=GREEN; memory[49*W+119]=GREEN;
            __sync_synchronize();
        } else if(mode==2) { /* Positive control: genuine CPU overwrite inside A. */
            for(int i=0;i<W*48;i++) memory[i]=GREEN;
            __sync_synchronize();
        }
        if(mode==3) {
            u32 *src=rsxMemalign(128,128), src_offset;
            src[0]=GREEN;src[1]=GREEN;rsxAddressToOffset(src,&src_offset);
            rsxSetTransferDataMode(ctx,GCM_TRANSFER_LOCAL_TO_LOCAL);
            rsxSetTransferDataFormat(ctx,8,8,8,1,1,1);
            rsxSetTransferDataOffset(ctx,base+49*PITCH+118*4,src_offset);
            finish();
        }
        sample(base,out);
        u32 *readback=rsxMemalign(4096,PITCH*H), readback_offset;
        memset(readback,0,PITCH*H);rsxAddressToOffset(readback,&readback_offset);
        rsxSetTransferImage(ctx,GCM_TRANSFER_LOCAL_TO_LOCAL,readback_offset,PITCH,0,0,out,PITCH,0,0,W,H,4);
        finish();
        output=readback;
        unsigned blue=0,red=0,green=0,other=0;
        for(int y=42;y<48;y++) for(int x=0;x<120;x++) {
            u32 c=output[y*W+x];
            if(c==BLUE)blue++;else if(c==RED)red++;else if(c==GREEN)green++;else other++;
        }
        fprintf(log,"OVERLAP blue=%u red=%u green=%u other=%u samples=%08x,%08x,%08x\n",blue,red,green,other,output[0],output[43*W+1],output[49*W+118]);
        char path[128]; snprintf(path,sizeof(path),"/dev_hdd0/tmp/rsx_alias_case%d.argb",mode);
        FILE *pixels=fopen(path,"wb"); if(pixels){fwrite(output,4,W*H,pixels);fclose(pixels);}
    }
    fprintf(log,"END\n"); fclose(log);
    return 0;
}
