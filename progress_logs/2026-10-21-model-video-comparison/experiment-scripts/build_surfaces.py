"""Recover a bounded, explicitly incomplete static-surface supplement for Spire."""
from pathlib import Path
import hashlib
import json
import struct
import sys

ROOT=Path(__file__).resolve().parent
REPO=ROOT.parents[2]
sys.path.insert(0,str(REPO/'tools'))
sys.path.insert(0,str(ROOT/'geometry-source'))
import package_sensor_catalog as package
from package_havok_convex import packfile, convex_shapes
from package_havok_local_convex import local_convex_shapes, transform_points
import mars_triangle_reader
from scipy.spatial import ConvexHull, QhullError
import numpy as np
from PIL import Image, ImageDraw, ImageFont

def hull_faces(points):
    try:
        return ConvexHull(points).simplices
    except QhullError:
        array=np.asarray(points,dtype=float)
        centered=array-array.mean(axis=0)
        _,singular,basis=np.linalg.svd(centered,full_matrices=False)
        if singular[1]<1e-9 or singular[2]>1e-7:
            raise ValueError('unsupported hull rank; visualization omitted')
        projected=centered@basis[:2].T
        order=ConvexHull(projected).vertices
        return [[order[0],order[i],order[i+1]] for i in range(1,len(order)-1)]


WORK=Path('/private/tmp/d1-model-video-20261021')
OUT=WORK/'surface-assets'
OUT.mkdir(exist_ok=True)
tags={}
for path in ('travel-source/tags','map20/tags-private-extractor'):
    tags.update(package.load_tags(ROOT/'geometry-source'/path))
binding=next(b for b in json.loads((ROOT/'geometry-source/travel-source/map-physics-joins.json').read_text())['bindings'] if b['map']==14)
assert binding['placement']['position']==[0,0,0]
assert binding['placement']['rotation']==[0,0,0,1]
compound=tags[int(binding['compound'],16)][1]
data,fixups,classes=packfile(compound)
assert classes==[{'offset':0,'name':'hkpStaticCompoundShape'}]
origin=data['start']
start=origin+fixups[32]
count=package.word(compound,origin+36)
assert start+count*64==origin+fixups[64]
imports={}
cursor=origin+data['exports']
while cursor+4<len(compound):
    relative=package.word(compound,cursor)
    if relative==0xffffffff:
        cursor+=4
        continue
    end=compound.index(b'\0',cursor+4)
    name=compound[cursor+4:end].decode()
    assert name[0] in ('i','t') and name[1:].isdigit()
    imports[origin+relative]=name
    cursor+=4+((end-cursor-4+1+3)//4)*4

decoded={}
refusals={}
missing=set()
surfaces=[]
for index in range(count):
    offset=start+index*64
    imported=imports.get(offset+48)
    if not imported or not imported.startswith('i'):
        continue
    tag=binding['instance_shapes'][int(imported[1:])]['shape']
    if int(tag,16) not in tags:
        missing.add(tag)
        continue
    if tag in refusals:
        continue
    if tag not in decoded:
        raw=tags[int(tag,16)][1]
        try:
            hulls,bounds=local_convex_shapes(raw)
            triangles=[]
            for hull in hulls:
                points=hull['vertices']
                for face in hull_faces(points):
                    triangles.append([points[int(i)] for i in face])
            for record in bounds.get('excluded_planar_records',[]):
                triangles.append(record['vertices'])
            profile='qualified local-convex vertices; convex-hull visualization triangulation'
        except ValueError:
            try:
                result=mars_triangle_reader.decode(raw)
                triangles=[t['points'] for t in result['triangles']]
                profile='bounded 06000000 compressed triangle/quad profile; source bounds checked'
            except ValueError:
                try:
                    hulls,_=convex_shapes(raw)
                    if not hulls:
                        raise ValueError('no supported convex records')
                    triangles=[]
                    for hull in hulls:
                        points=hull['vertices']
                        for face in hull_faces(points):
                            triangles.append([points[int(i)] for i in face])
                    profile='convex-vertex shape; convex-hull visualization triangulation'
                except (ValueError,AssertionError) as error:
                    refusals[tag]=str(error)
                    continue
        decoded[tag]={'triangles':triangles,'profile':profile,'sha256':hashlib.sha256(raw).hexdigest()}
    pose=list(struct.unpack_from('>12f',compound,offset))
    for ordinal,triangle in enumerate(decoded[tag]['triangles']):
        points=transform_points(triangle,pose[:3],pose[4:8],pose[8:11])
        surfaces.append({'asset':tag,'instance':index,'primitive_visualization':ordinal,'points':points})

features=json.loads((WORK/'assets/spire/geometry/map-14.json').read_text())
target=next(f for f in features if f['id']=='S044')
center=[sum(x)/2 for x in zip(target['minimum'],target['maximum'])]
# This is a source-feature-centered crop, not an inferred player position.
radius=120
near=[t for t in surfaces if any(abs(p[0]-center[0])<radius and abs(p[1]-center[1])<radius for p in t['points'])]
receipt={
    'map':14,'source_compound':binding['compound'],'source_compound_sha256':hashlib.sha256(compound).hexdigest(),
    'scope':'Primary static compound, available supported instance assets only. Terrain wrappers, missing/unsupported assets, dynamic doors/actors and activation filters are not reconstructed. No camera registration or traversability claim.',
    'declared_instances':count,'decoded_assets':{k:{key:value for key,value in v.items() if key!='triangles'} for k,v in decoded.items()},
    'missing_assets':sorted(missing),'refused_assets':refusals,
    'all_surface_triangles':len(surfaces),'crop_triangles':len(near),
    'crop':{'source_feature':'S044','center':center,'xy_half_extent':radius},
    'triangulation':'Convex-hull faces are visualization surfaces reconstructed from decoded convex vertices, not original render triangles. Native collision margin and winding remain unqualified.',
    'triangles':near}
(OUT/'map-14-surfaces.json').write_text(json.dumps(receipt,separators=(',',':'))+'\n')
font=ImageFont.truetype('/System/Library/Fonts/Menlo.ttc',15)
for view in ('top','iso','side'):
    def project(p):
        x,y,z=[p[i]-center[i] for i in range(3)]
        if view=='top':return (x,y)
        if view=='side':return(x,z)
        return(x-0.6*y,z-0.35*x-0.35*y)
    scale=4
    def pixel(p):
        x,y=project(p);return(800+x*scale,510-y*scale)
    im=Image.new('RGB',(1600,1000),'#101820');draw=ImageDraw.Draw(im)
    for triangle in near:
        pts=[pixel(p) for p in triangle['points']]
        draw.line(pts+[pts[0]],fill='#42616c',width=1)
    for f in features:
        vertices=f.get('vertices') or ([f['position']] if f.get('position') else [])
        if not vertices or not any(abs(p[0]-center[0])<radius and abs(p[1]-center[1])<radius for p in vertices):continue
        pts=[pixel(p) for p in vertices];color='#ffce7a'
        if len(pts)>2:draw.line(pts+[pts[0]],fill=color,width=2)
        draw.text(pts[0],f['id'],fill=color,font=font)
    draw.rectangle((0,0,1600,86),fill='#101820')
    draw.text((15,12),f'Map 14 {view}: partial physical surfaces + source features; source XYZ, Z-up',fill='white',font=font)
    draw.text((15,36),'Missing assets/terrain/dynamic objects omitted. Not complete scenery, walkability or registered player position.',fill='white',font=font)
    draw.text((15,60),'Crop centered on authored S044, not on a video-derived pose. Amber: authored volume vertices/landmark IDs.',fill='white',font=font)
    im.save(OUT/f'map-14-surfaces-{view}.png')
print(json.dumps({k:receipt[k] for k in ('declared_instances','all_surface_triangles','crop_triangles')}))
print('decoded assets',len(decoded),'missing',len(missing),'refused',len(refusals))
