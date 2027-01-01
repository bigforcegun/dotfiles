"""Add led.s to the original 1.0.7 image.  usage: build.py ORIGINAL.bin OUTPUT.bin"""
import hashlib,re,struct,subprocess,sys,tempfile
from pathlib import Path
HERE=Path(__file__).resolve().parent; ORIGINAL,OUTPUT=sys.argv[1:]; TMP=Path(tempfile.mkdtemp())
BASE=0x08000000; NEW=0x0800f800; SITE=0x0800a7de
src=open(HERE/'led.s').read()
equ=dict(re.findall(r'\.equ (\w+),\s+(0x[0-9a-f]+|\d+)',src))
ext=[k for k,v in equ.items() if int(v,0)>=BASE and int(v,0)<0x20000000]
tmp=re.sub(r'\.equ (%s),.*\n'%'|'.join(ext),'\n',src)
marks=[]
def sub(m): marks.append(m[1]); return f'.Lx{len(marks)-1}: .short 0xf7ff, 0xfffe'
tmp=re.sub(r'\bbl\s+(%s)\b'%'|'.join(ext),sub,tmp).replace('.Lx','Lx')
open(TMP/'led.s','w').write(tmp)
subprocess.run(['clang','--target=thumbv6m-none-eabi','-mcpu=cortex-m0','-c',str(TMP/'led.s'),'-o',str(TMP/'led.o')],check=True)
e=open(TMP/'led.o','rb').read()
shoff=struct.unpack_from('<I',e,32)[0]; n,si=struct.unpack_from('<HH',e,48)
S=[struct.unpack_from('<10I',e,shoff+40*i) for i in range(n)]
nm=lambda o,t:e[t+o:e.index(b'\0',t+o)].decode()
T=[nm(s[0],S[si][4]) for s in S]
code=bytearray(e[S[T.index('.text')][4]:][:S[T.index('.text')][5]])
sy=S[T.index('.symtab')]; st=S[sy[6]][4]
sym={nm(a,st):v for a,v,*_ in (struct.unpack_from('<IIIBBH',e,sy[4]+16*i) for i in range(sy[5]//16)) if a}
assert not any(x.startswith('.rel.text') or x.startswith('.rela.text') for x in T),T
def bl(pc,to):
    o=to-(pc+4); assert -(1<<24)<=o<(1<<24) and not o&1
    s=(o>>24)&1; i1=(o>>23)&1; i2=(o>>22)&1
    return struct.pack('<HH',0xf000|s<<10|(o>>12)&0x3ff,0xd000|(1-(i1^s))<<13|(1-(i2^s))<<11|(o>>1)&0x7ff)
for i,name in enumerate(marks):
    a=sym[f'Lx{i}']; assert code[a:a+4]==b'\xff\xf7\xfe\xff'; code[a:a+4]=bl(NEW+a,int(equ[name],0))
old=open(ORIGINAL,'rb').read(); new=bytearray(old)
assert old[SITE-BASE:SITE-BASE+4]==bl(SITE,0x0800a6ee)
assert set(old[NEW-BASE:NEW-BASE+2048])=={255}
new[SITE-BASE:SITE-BASE+4]=bl(SITE,NEW); new[NEW-BASE:NEW-BASE+len(code)]=code
open(OUTPUT,'wb').write(new)
d=[i for i in range(len(old)) if old[i]!=new[i]]
print('insert size',len(code),'bytes; changed bytes',len(d)); print('call site',hex(SITE),old[SITE-BASE:SITE-BASE+4].hex(' '),'->',new[SITE-BASE:SITE-BASE+4].hex(' '))
print('2K pages touched',sorted({hex(BASE+(i&~2047)) for i in d})); print('sha256',hashlib.sha256(new).hexdigest())
