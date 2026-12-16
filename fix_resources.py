import struct, sys
from pathlib import Path
p=Path(sys.argv[1]); b=bytearray(p.read_bytes()); pe=struct.unpack_from('<I',b,60)[0]; n=struct.unpack_from('<H',b,pe+6)[0]; opt=struct.unpack_from('<H',b,pe+20)[0]; s=pe+24+opt
for i in range(n):
 o=s+40*i
 if b[o:o+8].rstrip(b'\0')==b'.rsrc':
  vs,va,rs,raw=struct.unpack_from('<4I',b,o+8); break
else: raise RuntimeError('Missing resource section')
ico=Path(__file__).with_name('app.ico').read_bytes(); count=struct.unpack_from('<H',ico,4)[0]; group=ico[:6]; blobs=[]
for i in range(count):
 e=ico[6+16*i:22+16*i]; size,off=struct.unpack_from('<II',e,8); group+=e[:12]+struct.pack('<H',i+1); blobs.append(ico[off:off+size])
for i,blob in enumerate([group]+blobs):
 pos=b.find(blob,raw,raw+rs); assert pos>=raw
 entry=raw+0x140+i*16
 assert struct.unpack_from('<I',b,entry+4)[0]==len(blob)
 struct.pack_into('<I',b,entry,va+pos-raw)
p.write_bytes(b)
