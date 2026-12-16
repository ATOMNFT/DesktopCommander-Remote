from PIL import Image, ImageDraw
import struct, io
from pathlib import Path
sizes=[16,24,32,48,64,128,256]
imgs=[]
for n in sizes:
    im=Image.new('RGBA',(256,256)); d=ImageDraw.Draw(im)
    d.rounded_rectangle((8,8,248,248),radius=50,fill='#142c4b',outline='#3d78a4',width=8)
    d.rounded_rectangle((42,50,214,175),radius=14,fill='#102038',outline='#e4f4ff',width=12)
    d.line([(70,88),(94,110),(70,132)],fill='#56e1c3',width=12,joint='curve')
    d.rounded_rectangle((109,125,160,136),radius=5,fill='#56e1c3')
    d.line((128,175,128,201),fill='#e4f4ff',width=12)
    d.rounded_rectangle((91,197,165,210),radius=6,fill='#e4f4ff')
    b=io.BytesIO(); im.resize((n,n),Image.Resampling.LANCZOS).save(b,format='PNG'); imgs.append(b.getvalue())
header=struct.pack('<HHH',0,1,len(sizes)); entries=b''; group=header; offset=6+16*len(sizes)
for i,(n,b) in enumerate(zip(sizes,imgs),1):
    e=struct.pack('<BBBBHHI',n%256,n%256,0,0,1,32,len(b)); entries+=e+struct.pack('<I',offset); group+=e+struct.pack('<H',i); offset+=len(b)
Path('app.ico').write_bytes(header+entries+b''.join(imgs))
# PE resource directory: root -> type -> name -> language -> data entry.
a=['.section .rsrc,"dr"','.balign 4','root:','.long 0,0','.short 0,0,0,2','.long 3, (icons-root)+0x80000000','.long 14, (groups-root)+0x80000000','icons:','.long 0,0',f'.short 0,0,0,{len(imgs)}']
for i in range(1,len(imgs)+1): a += [f'.long {i}, (lang{i}-root)+0x80000000']
a += ['groups:','.long 0,0','.short 0,0,0,1','.long 101, (lang0-root)+0x80000000']
for i in range(len(imgs)+1): a += [f'lang{i}:','.long 0,0','.short 0,0,0,1',f'.long 1033, data{i}-root']
for i,b in enumerate([group]+imgs): a += [f'data{i}:',f'.rva blob{i}',f'.long {len(b)},0,0']
for i,b in enumerate([group]+imgs):
    a += ['.balign 4',f'blob{i}:']; a += ['.byte '+','.join(str(x) for x in b[j:j+32]) for j in range(0,len(b),32)]
Path('icon-resource.asm').write_text('\n'.join(a)+'\n')
