from PIL import Image, ImageDraw
from pathlib import Path
import struct
out=Path('tray_icons'); out.mkdir(exist_ok=True)
colors={'running':'#22c55e','stopped':'#94a3b8','pending':'#f59e0b','recovering':'#38bdf8','failed':'#ef4444'}
for name,color in colors.items():
    im=Image.open('app.ico').convert('RGBA').resize((128,128),Image.Resampling.LANCZOS)
    d=ImageDraw.Draw(im)
    d.ellipse((77,77,125,125),fill='#142c4b')
    d.ellipse((84,84,118,118),fill=color)
    im=im.resize((32,32),Image.Resampling.LANCZOS)
    # Windows icon resource: bottom-up BGRA DIB plus DWORD-aligned AND mask.
    pixels=bytearray(); mask=bytearray()
    for y in range(31,-1,-1):
        row=0
        for x in range(32):
            r,g,b,a=im.getpixel((x,y)); pixels.extend((b,g,r,a))
            if a==0: row |= 1<<(31-x)
        mask.extend(row.to_bytes(4,'big'))
    header=struct.pack('<IiiHHIIiiII',40,32,64,1,32,0,len(pixels),0,0,0,0)
    (out/(name+'.bin')).write_bytes(header+pixels+mask)
    im.save(out/(name+'.png'))
