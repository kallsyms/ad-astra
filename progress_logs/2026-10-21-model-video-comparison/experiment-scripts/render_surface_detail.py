"""Make labeled, unregistered source-centered views of recovered surfaces."""
from pathlib import Path
import gzip
import json
import math
from PIL import Image,ImageDraw,ImageFont

ROOT=Path('/private/tmp/d1-model-video-20261021/surface-assets')
with gzip.open(ROOT/'map-14-surfaces.json.gz','rt') as f:
    source=json.load(f)
features=json.loads((ROOT.parent/'assets/spire/geometry/map-14.json').read_text())
center=next(f['position'] for f in features if f['id']=='S474')
near=[]
for tri in source['triangles']:
    points=tri['points']
    centroid=[sum(p[i] for p in points)/3 for i in range(3)]
    if abs(centroid[0]-center[0])<45 and abs(centroid[1]-center[1])<45 and center[2]-30<centroid[2]<center[2]+15:
        near.append(tri)
summary={k:v for k,v in source.items() if k!='triangles'}
summary['detail_crop']={'center_source_feature':'S474','center':center,'xy_half_extent':45,'z_centroid_range':[center[2]-30,center[2]+15], 'triangles':len(near)}
(ROOT/'index.json').write_text(json.dumps(summary,indent=2)+'\n')
font=ImageFont.truetype('/System/Library/Fonts/Menlo.ttc',16)
for label,angle in [('east',0),('north',math.pi/2),('west',math.pi),('south',math.pi*1.5)]:
    def coordinates(p):
        x,y,z=[p[i]-center[i] for i in range(3)]
        u=math.cos(angle)*x-math.sin(angle)*y
        depth=math.sin(angle)*x+math.cos(angle)*y
        return u,z-depth*0.45,depth+z*0.2
    def xy(p):
        x,y,_=coordinates(p);return(800+x*14,560-y*14)
    ordered=sorted(near,key=lambda t:sum(coordinates(p)[2] for p in t['points'])/3,reverse=True)
    image=Image.new('RGB',(1600,1000),'#101820');draw=ImageDraw.Draw(image)
    for tri in ordered:
        a,b,c=tri['points']
        u=[b[i]-a[i] for i in range(3)];v=[c[i]-a[i] for i in range(3)]
        normal=[u[1]*v[2]-u[2]*v[1],u[2]*v[0]-u[0]*v[2],u[0]*v[1]-u[1]*v[0]]
        length=math.sqrt(sum(n*n for n in normal))
        shade=0.3 if length==0 else 0.3+0.6*abs((normal[0]*0.4+normal[1]*0.2+normal[2]*0.8)/length)
        color=tuple(int(c*shade) for c in (145,185,201))
        draw.polygon([xy(p) for p in tri['points']],fill=color)
    for f in features:
        vertices=f.get('vertices') or ([f['position']] if f.get('position') else [])
        if not vertices or not all(abs(p[0]-center[0])<45 and abs(p[1]-center[1])<45 for p in vertices):continue
        if f['kind']=='volume' and f['id']!='S044':continue
        points=[xy(p) for p in vertices]
        if len(points)>2:draw.line(points+[points[0]],fill='#ffce7a',width=2)
        draw.text(points[0],f['id'],fill='#ffce7a',font=font)
    draw.rectangle((0,0,1600,95),fill='#101820')
    draw.text((12,10),f'Map 14 source-centered surface detail ({label} axis view), source XYZ Z-up',fill='white',font=font)
    draw.text((12,37),'Unregistered orthographic view; not the video camera. Cropped around S474; see index.json.',fill='white',font=font)
    draw.text((12,64),'Partial static physics surfaces; omitted assets/terrain/dynamic objects. Amber overlay is shown through surfaces.',fill='white',font=font)
    image.save(ROOT/f'detail-{label}.png')
print(len(near),'detail triangles rendered')
