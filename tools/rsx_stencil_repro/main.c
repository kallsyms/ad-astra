/* Standalone RSX color-disabled stencil / fragment execution probe. No game resources. */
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
    rsxSetDepthTestEnable(ctx,GCM_TRUE); rsxSetDepthFunc(ctx,GCM_ALWAYS); rsxSetDepthWriteEnable(ctx,GCM_FALSE);
    rsxSetBlendEnable(ctx,GCM_FALSE); rsxSetCullFaceEnable(ctx,GCM_FALSE);
}
static void method(u32 reg,u32 value)
{
    /* Each raw method is emitted directly; this small test fits the 64KiB FIFO. */
    *ctx->current++=(1u<<18)|reg; *ctx->current++=value;
}
static void quad(void) { rsxDrawVertexArray(ctx,GCM_TYPE_TRIANGLES,0,6); }
int main(void)
{
    FILE *log=fopen("/dev_hdd0/tmp/rsx_stencil_repro.txt","wb");
    if(!log)return 1;
    setvbuf(log,NULL,_IONBF,0);
    fprintf(log,"RSX_STENCIL_REPRO version=7\n");
    void *host=memalign(1024*1024,1024*1024);
    if(rsxInit(&ctx,65536,1024*1024,host))return 2;
    u32 *depth=rsxMemalign(4096,PITCH*H);rsxAddressToOffset(depth,&depth_offset);
    vp=(rsxVertexProgram*)vertex_program;fp=(rsxFragmentProgram*)fragment_program;
    rsxFragmentProgram *kill=(rsxFragmentProgram*)kill_program;
    u32 size,kill_offset;void *code;
    rsxVertexProgramGetUCode(vp,&vp_code,&size);
    rsxFragmentProgramGetUCode(fp,&code,&size);
    void *fragment=rsxMemalign(256,size);memcpy(fragment,code,size);rsxAddressToOffset(fragment,&fp_offset);
    rsxFragmentProgramGetUCode(kill,&code,&size);
    void *kill_mem=rsxMemalign(256,size);memcpy(kill_mem,code,size);rsxAddressToOffset(kill_mem,&kill_offset);
    const float v[]={-1,1,0,1,0,0,-1,-1,0,1,0,1,1,1,0,1,1,0,
                     1,1,0,1,1,0,-1,-1,0,1,0,1,1,-1,0,1,1,1};
    void *vertices=rsxMemalign(128,sizeof(v));memcpy(vertices,v,sizeof(v));rsxAddressToOffset(vertices,&vertices_offset);
    u32 *output=rsxMemalign(4096,PITCH*H),out;
    u32 *readback=rsxMemalign(4096,PITCH*H),rb;
    rsxAddressToOffset(output,&out);rsxAddressToOffset(readback,&rb);
    rsxLoadVertexProgram(ctx,vp,vp_code);
    rsxBindVertexArrayAttrib(ctx,GCM_VERTEX_ATTRIB_POS,0,vertices_offset,24,4,GCM_VERTEX_DATA_TYPE_F32,GCM_LOCATION_RSX);
    rsxBindVertexArrayAttrib(ctx,GCM_VERTEX_ATTRIB_TEX0,0,vertices_offset+16,24,2,GCM_VERTEX_DATA_TYPE_F32,GCM_LOCATION_RSX);
    /* Warm the valid pipeline before measuring state changes. */
    target(out,W,H);rsxSetStencilTestEnable(ctx,GCM_FALSE);
    rsxLoadFragmentProgramLocation(ctx,fp,fp_offset,GCM_LOCATION_RSX);
    quad();finish();
    for(int mode=0;mode<6;mode++) {
        int discard_shader=mode%3!=0, kill_flag=mode%3==1, color=mode>=3;
        fprintf(log,"BEGIN case=%d discard=%d kill_flag=%d color_write=%d\n",mode,discard_shader,kill_flag,color);
        target(out,W,H);rsxSetStencilMask(ctx,255);rsxSetDepthWriteEnable(ctx,GCM_TRUE);
        rsxSetClearDepthStencil(ctx,0xffffff00);rsxSetClearColor(ctx,RED);
        rsxClearSurface(ctx,GCM_CLEAR_A|GCM_CLEAR_R|GCM_CLEAR_G|GCM_CLEAR_B|GCM_CLEAR_S|GCM_CLEAR_Z);finish();
        rsxSetDepthWriteEnable(ctx,GCM_TRUE);
        rsxSetAlphaTestEnable(ctx,GCM_FALSE);
        rsxSetStencilTestEnable(ctx,GCM_TRUE);rsxSetStencilFunc(ctx,GCM_ALWAYS,0,255);
        rsxSetStencilMask(ctx,16);rsxSetStencilOp(ctx,GCM_KEEP,GCM_KEEP,GCM_INVERT);
        rsxSetColorMask(ctx,color ? 0x01010101 : 0);
        rsxLoadFragmentProgramLocation(ctx,discard_shader?kill:fp,discard_shader?kill_offset:fp_offset,GCM_LOCATION_RSX);
        /* NV4097_SET_SHADER_CONTROL: same temp count as preview, explicit KIL flag. */
        method(0x1d60,0x03000000|((discard_shader?kill:fp)->fp_control & 0x40)|(kill_flag?0x80:0));
        quad();finish();
        rsxSetTransferImage(ctx,GCM_TRANSFER_LOCAL_TO_LOCAL,rb,PITCH,0,0,out,PITCH,0,0,W,H,4);finish();
        unsigned first_green=0,first_red=0;
        for(int i=0;i<W*H;i++){first_green+=readback[i]==GREEN;first_red+=readback[i]==RED;}
        fprintf(log,"FIRST case=%d green=%u red=%u sample=%08x\n",mode,first_green,first_red,readback[W*H/2]);
        /* Clear only color so the second draw measures the stencil side effect. */
        rsxSetColorMask(ctx,0x01010101);rsxSetClearColor(ctx,RED);
        rsxClearSurface(ctx,GCM_CLEAR_A|GCM_CLEAR_R|GCM_CLEAR_G|GCM_CLEAR_B);
        rsxSetStencilFunc(ctx,GCM_NOTEQUAL,0,16);rsxSetStencilMask(ctx,0);
        rsxSetStencilOp(ctx,GCM_KEEP,GCM_KEEP,GCM_KEEP);
        rsxLoadFragmentProgramLocation(ctx,fp,fp_offset,GCM_LOCATION_RSX);
        quad();finish();
        memset(readback,0,PITCH*H);
        rsxSetTransferImage(ctx,GCM_TRANSFER_LOCAL_TO_LOCAL,rb,PITCH,0,0,out,PITCH,0,0,W,H,4);finish();
        unsigned green=0,red=0,other=0;
        for(int i=0;i<W*H;i++){if(readback[i]==GREEN)green++;else if(readback[i]==RED)red++;else other++;}
        fprintf(log,"RESULT case=%d green=%u red=%u other=%u sample=%08x\n",mode,green,red,other,readback[W*H/2]);
    }
    fprintf(log,"END\n");fclose(log);return 0;
}
