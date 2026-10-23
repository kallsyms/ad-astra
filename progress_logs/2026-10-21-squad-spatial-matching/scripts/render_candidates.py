from pathlib import Path
import sys, json, math
import numpy as np
from PIL import Image, ImageDraw
ROOT=Path(__file__).resolve().parent
sys.path.insert(0,str(ROOT.parent/'20261021-spawn-camera'))
import camera_probe as camera
scene=ROOT.parent/'20261021-spawn-camera/assets/room.npz'
rows=json.loads((ROOT/'squads.json').read_text())['squads']
features=[]
for row in rows:
 for index,entry in enumerate(row['definition']['placement_sources']['points']+row['definition']['placement_sources']['regions']):
  features.append(dict(id=f"{row['name']}:{index}",position=entry['position']))
(ROOT/'features.json').write_text(json.dumps(features,indent=2))
for name,eye,target in [('wave2-near',[48,-137,65.5],[37,-165,65]),('wave2-front',[42,-145,65],[37,-165,65]),('wave3-near',[85,-101,62],[111,-85,61]),('wave3-front',[95,-94,61],[111,-85,61])]:
 direction=np.asarray(target)-eye
 pose=dict(eye=eye,yaw=float(np.degrees(np.arctan2(direction[1],direction[0]))),pitch=float(np.degrees(np.arctan2(direction[2],np.linalg.norm(direction[:2])))),roll=0,vertical_fov_degrees=55,width=640,height=360,near=.1,far=150)
 camera.render(scene,pose,ROOT/'renders'/name,features)
 print(name,flush=True)
image=Image.new('RGB',(950,800),'#18222b');draw=ImageDraw.Draw(image)
def xy(p):return (70+(p[0]+10)*5,730-(p[1]+185)*4)
with np.load(scene) as s:
 triangles=s['triangles'];centers=triangles.mean(axis=1);choose=(centers[:,2]>55)&(centers[:,2]<78)
 for tri in triangles[choose][::18]:draw.line([xy(p) for p in tri]+[xy(tri[0])],fill='#34444e',width=1)
colors=['#ef9e45','#e8cc42','#5bd0ef','#5bd0ef','#e274e7','#e274e7','#7ee58d','#7ee58d','#7ee58d','#999999','#999999']
for row,color in zip(rows,colors):
 records=row['definition']['placement_sources']['points']+row['definition']['placement_sources']['regions'];points=[r['position'] for r in records]
 for point in points:
  x,y=xy(point);draw.ellipse((x-5,y-5,x+5,y+5),fill=color)
 x,y=xy(np.mean(points,axis=0));draw.text((x+6,y+6),row['name'],fill=color)
for x in range(0,141,20):draw.text(xy([x,-180,0]),f'X={x}',fill='white')
draw.text((20,15),'Iron Line: authored squad placement sources (XY). No active demand inferred.',fill='white')
draw.text((20,34),'Sparse physics projection is context only. Points/regions are not firing areas or safe floors.',fill='white')
image.save(ROOT/'spatial-overview.png')
