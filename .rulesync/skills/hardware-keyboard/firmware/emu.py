"""Run both images in an emulated Cortex-M0.  usage: emu.py ORIGINAL.bin PATCHED.bin   (needs unicorn)"""
import struct,random,sys
from unicorn import *
from unicorn.arm_const import *
B=0x08000000; STOP=0x0800ff00
ORIG=open(sys.argv[1],'rb').read(); NEW=open(sys.argv[2],'rb').read()
g=lambda b,a:struct.unpack_from('<I',b,a-B)[0]
TAB=g(ORIG,0x8003a58); BUF=g(ORIG,0x8003a5c); CFG=0x20002a80; DATA=0x20003e00; SP=0x20003d00
R=[UC_ARM_REG_R0,UC_ARM_REG_R1,UC_ARM_REG_R2,UC_ARM_REG_R3,UC_ARM_REG_R4,UC_ARM_REG_R5,UC_ARM_REG_R6,UC_ARM_REG_R7]
class M:
    def __init__(s,img):
        s.u=u=Uc(UC_ARCH_ARM,UC_MODE_THUMB|UC_MODE_MCLASS); u.ctl_set_cpu_model(UC_CPU_ARM_CORTEX_M0)
        u.mem_map(B,0x20000); u.mem_write(B,img); u.mem_map(0x20000000,0x4000); u.mem_map(0x40000000,0x30000); u.mem_map(0x48000000,0x2000); u.mem_map(0xe0000000,0x100000)
        u.mem_write(0x20000c00,ORIG[0xf364:0xf364+0x3e8]); s.ms=1000; s.sent=[]; s.flush=0; s.w=[]
        for a,f in ((0x800b794,s.send),(0x8003be2,s.fl),(0x800ae04,s.tm),(0x800ae8c,s.el)): u.hook_add(UC_HOOK_CODE,f,begin=a,end=a)
        u.hook_add(UC_HOOK_MEM_WRITE,lambda u,t,a,n,v,d:s.w.append((a,n)))
    def ret(s): s.u.reg_write(UC_ARM_REG_PC,s.u.reg_read(UC_ARM_REG_LR))
    def send(s,u,a,n,d): s.sent.append(bytes(u.mem_read(u.reg_read(R[0]),u.reg_read(R[1])))); s.ret()
    def fl(s,u,a,n,d): s.flush+=1; s.ret()
    def tm(s,u,a,n,d): u.reg_write(R[0],s.ms); s.ret()
    def el(s,u,a,n,d): u.reg_write(R[0],(s.ms-u.reg_read(R[0]))&0xffffffff); s.ret()
    def call(s,f,*a,limit=400000):
        s.w=[]; u=s.u
        for r,v in zip(R,a): u.reg_write(r,v)
        keep=[0x11110000+i for i in range(4)]
        for r,v in zip(R[4:],keep): u.reg_write(r,v)
        u.reg_write(UC_ARM_REG_SP,SP); u.reg_write(UC_ARM_REG_LR,STOP|1); u.emu_start(f|1,STOP,count=limit)
        ok=u.reg_read(UC_ARM_REG_PC)==STOP
        if ok: assert u.reg_read(UC_ARM_REG_SP)==SP and [u.reg_read(r) for r in R[4:]]==keep,'registers broken'
        return ok
    def via(s,*b,**k):
        s.sent=[]; p=bytes(b)+bytes(32-len(b)); s.u.mem_write(DATA,p); return s.call(0x0800a7d0,DATA,32,**k)
    def task(s,n=1):
        for _ in range(n): s.ms+=11; assert s.call(0x08008ed0),'task stuck'
    def led(s,i):
        d,r,gg,b=ORIG[TAB-B+4*i:TAB-B+4*i+4]; p=BUF+(d&3)*0xda; return tuple(s.u.mem_read(p+x,1)[0] for x in (r,gg,b))
    def ram(s): return bytes(s.u.mem_read(0x20000000,0x3c00))
def ready(img):
    m=M(img); m.u.mem_write(CFG,bytes([1|38<<2,128,255,254,127,255])); m.task(12); return m
if __name__=='__main__':
    ok=lambda n,c:print(('PASS ' if c else 'FAIL ')+n)
    m=ready(ORIG); rejected=[]
    for c in (0x24,0x25,0x26,0x27): m.via(c); rejected.append(m.sent and m.sent[0][0]==0xff)
    ok('stock firmware answers 0xff to 0x24-0x27',all(rejected))
    m=ready(NEW); f=m.flush; m.via(7,3,2,1); m.task(60)
    ok('loop runs: solid effect lights all keys, flushes %d'%(m.flush-f),m.flush-f>5 and sum(any(m.led(i)) for i in range(105))>=100); solid=[m.led(i) for i in range(105)]; print('  solid colours:',set(solid))
    print('table',hex(TAB),'buffer',hex(BUF),'flushes',m.flush)
    m.via(0x27); ok('0x27 reports 105 LEDs',m.sent and m.sent[0][:2]==bytes([0x27,105]))
    before=[m.led(i) for i in range(105)]; m.via(0x24,0,1,9,8,7); ok('data ignored while effects run',before==[m.led(i) for i in range(105)] and not m.sent)
    m.via(0x25); ok('0x25 acknowledged',m.sent[0][:2]==bytes([0x25,1])); m.task(20); ok('all dark after mode on',all(m.led(i)==(0,0,0) for i in range(105)))
    random.seed(1); want=[tuple(random.randrange(256) for _ in range(3)) for _ in range(105)]
    f=m.flush
    for s in range(0,105,9):
        c=want[s:s+9]; m.via(0x24,s,len(c)|(0x80 if s+9<105 else 0),*[x for t in c for x in t])
    ok('whole frame sent to LEDs exactly once (%d)'%(m.flush-f),m.flush-f==1)
    ok('105 LEDs hold 105 colours',[m.led(i) for i in range(105)]==want); f=m.flush; m.task(400)
    ok('picture survives 400 loop passes',[m.led(i) for i in range(105)]==want)
    f=m.flush; m.via(0x24,47,1,255,0,0); ok('single LED 47 red and shown, others untouched',m.flush==f+1 and m.led(47)==(255,0,0) and all(m.led(i)==want[i] for i in range(105) if i!=47))
    bad=0
    for s in range(256):
        for c in (0,1,9,10,0x80,0x89,255):
            r=m.ram(); assert m.via(0x24,s,c,*[0xAA]*29)
            for a,n in m.w:
                if not (SP-256<=a<SP or BUF<=a<BUF+4*0xda or a in (0x2000108b,) or a>=0x40000000): bad+=1
    ok('no stray writes for any start/count',bad==0)
    m.via(0x26); m.task(60); ok('0x26 acknowledged, solid effect redrawn',m.sent[0][:2]==bytes([0x26,1]) and m.u.mem_read(CFG,1)[0]==(1|1<<2) and [m.led(i) for i in range(105)]==solid and solid[0]!=(0xAA,)*3)
    m.via(7,3,2,38); m.task(60); ok('existing effect switch still works',m.u.mem_read(CFG,1)[0]==(1|38<<2))
    n=stuck=diff=0
    for c in [x for x in range(256) if not 0x24<=x<=0x27]:
        for k in range(12 if c<0x14 else 2):
            p=[c]+[random.randrange(256) if k%2 else random.choice((0,1,2,3,4,5)) for _ in range(31)]
            a,b=ready(ORIG),ready(NEW); ra,rb=a.via(*p),b.via(*p); n+=1
            if not ra or not rb: stuck+=1
            if ra!=rb or a.sent!=b.sent or a.ram()!=b.ram(): diff+=1; print('diff',p[:6],ra,rb)
    ok(f'old commands identical to original: {n} runs, {stuck} not finished in either image',diff==0)
