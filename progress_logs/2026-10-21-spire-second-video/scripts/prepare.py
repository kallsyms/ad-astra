from pathlib import Path
import hashlib,json
from PIL import Image,ImageDraw,ImageFont
root=Path(__file__).resolve().parent
out=root/'frames';out.mkdir(exist_ok=True)
font=ImageFont.truetype('/System/Library/Fonts/Menlo.ttc',17)
for src in sorted((root/'raw-frames').glob('*.jpg')):
 t=int(src.stem); im=Image.open(src).convert('RGB'); canvas=Image.new('RGB',(640,386));canvas.paste(im,(0,26));ImageDraw.Draw(canvas).text((6,3),f'Video B | {t//60:02}:{t%60:02} | source second {t}',font=font,fill='white');canvas.save(out/src.name,quality=93)
m=json.load(open('/private/tmp/d1-second-spire-metadata.json'))
meta={k:m.get(k) for k in ['id','title','uploader','upload_date','duration','webpage_url']}
meta.update(format_id='134',width=640,height=360,fps=30,audio=False,source_sha256=hashlib.sha256((root/'source.mp4').read_bytes()).hexdigest(),sampling='ffmpeg accurate seek 420s; select every 30th decoded frame through 650s; 30fps source. External timestamps added; source seconds nominal, one-frame tolerance.',version='Upload date is not game build identification; patch and selected difficulty unverified.')
(root/'source.json').write_text(json.dumps(meta,indent=2)+'\n')
