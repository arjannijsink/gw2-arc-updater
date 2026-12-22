"""Draws assets/splash.jpg and assets/icon.ico (original artwork: a dragon eye).

Usage, from the repo root: python3 tools/make_art.py path/to/Cinzel.ttf
Needs numpy and Pillow. Font: Cinzel (SIL OFL), github.com/google/fonts, ofl/cinzel.
"""
import sys
import numpy as np
from PIL import Image, ImageDraw, ImageEnhance, ImageFilter, ImageFont
FONT=sys.argv[1]
def lerp(a,b,t): return a+(b-a)*t
def ss(a,b,x):
    t=np.clip((x-a)/(b-a),0,1); return t*t*(3-2*t)
def noise(h,w,cy,cx,rng):
    g=rng.random((cy+3,cx+3)).astype(np.float32)
    im=Image.fromarray(g).resize((int(w*(cx+3)/cx),int(h*(cy+3)/cy)),Image.BICUBIC)
    return np.asarray(im)[:h,:w]
def fbm(h,w,cells,oct,rng,ax=1.0,gain=.5):
    o=np.zeros((h,w),np.float32);a=1;s=0
    for i in range(oct):
        c=cells*2**i
        o+=a*noise(h,w,max(1,int(c*h/w*ax)),max(1,int(c)),rng);s+=a;a*=gain
    return o/s
def blur(a,s):
    if a.ndim==3: return np.dstack([blur(a[...,i],s) for i in range(a.shape[2])])
    p=int(s*3)+1; b=np.pad(a,p,mode='edge'); h,w=b.shape
    fy=np.fft.fftfreq(h)[:,None]; fx=np.fft.rfftfreq(w)[None]
    g=np.exp(-2*np.pi**2*s*s*(fx*fx+fy*fy))
    return np.fft.irfft2(np.fft.rfft2(b)*g,s=(h,w))[p:-p,p:-p].astype(np.float32)
def samp(a,y,x):
    h,w=a.shape; y=np.clip(y,0,h-1.001); x=np.clip(x,0,w-1.001)
    y0=y.astype(int);x0=x.astype(int);fy=y-y0;fx=x-x0
    return (a[y0,x0]*(1-fx)+a[y0,x0+1]*fx)*(1-fy)+(a[y0+1,x0]*(1-fx)+a[y0+1,x0+1]*fx)*fy
def tone(c):
    c=np.maximum(c,0); c=c*(2.51*c+.03)/(c*(2.43*c+.59)+.14)
    return np.clip(c,0,1)**(1/2.2)
def over(c,m,col): return c*(1-m[...,None])+np.asarray(col,np.float32)*m[...,None]
def embers(h,w,n,rng,cx,spread,ymax,size=1.0):
    e=np.zeros((h,w,3),np.float32)
    for _ in range(n):
        x=rng.normal(cx,spread);y=ymax-abs(rng.normal(0,h*.38));r=rng.choice([.8,1,1.3,1.9,2.8],p=[.35,.3,.2,.1,.05])*size
        an=rng.uniform(-2.4,-.7);L=rng.uniform(0,3)*r
        x0,x1=int(x-16),int(x+17);y0,y1=int(y-16),int(y+17)
        if x0<0 or y0<0 or x1>=w or y1>=h: continue
        yy,xx=np.mgrid[y0:y1,x0:x1];dx=xx-x;dy=yy-y
        t=np.clip(dx*np.cos(an)+dy*np.sin(an),-L,L);d=np.hypot(dx-t*np.cos(an),dy-t*np.sin(an))
        g=np.exp(-(d/r)**2)*rng.uniform(1.2,5)
        e[y0:y1,x0:x1]+=g[...,None]*np.array([1,.36,.08])
    return e*.9+blur(e,2.2)*.8+blur(e,11)*1.1
def font(size,wght):
    t=ImageFont.truetype(FONT,size);t.set_variation_by_axes([wght]);return t
def spaced(h,w,txt,f,cy,track,s=2):
    im=Image.new('L',(w*s,h*s));d=ImageDraw.Draw(im)
    W=sum(d.textlength(c,font=f)+track*s for c in txt)-track*s
    x=(w*s-W)/2
    for c in txt:
        d.text((x,cy*s),c,font=f,fill=255,anchor='lm');x+=d.textlength(c,font=f)+track*s
    return np.asarray(im.resize((w,h),Image.LANCZOS)).astype(np.float32)/255,W/s
def title(c,h,w,cy,size,rule,track=10):
    m,W=spaced(h,w,"GW2 ARC UPDATER",font(size*2,800),cy,track)
    sh=blur(m,14); c=c*(1-.8*np.clip(sh*1.6,0,1))[...,None]
    yy=np.mgrid[0:h,0:w][0]; t=np.clip((yy-(cy-size*.36))/(size*.72),0,1)[...,None]
    g=lerp(np.array([1.0,.86,.62]),np.array([.62,.30,.11]),t**1.2)
    # bevel light from above
    gy=np.gradient(blur(m,1.3),axis=0); g=g+np.clip(gy,0,1)[...,None]*2.2*np.array([1,.85,.6])-np.clip(-gy,0,1)[...,None]*.7
    c=c*(1-m[...,None])+np.clip(g,.03,3)*m[...,None]
    c+=blur(m,22)[...,None]*np.array(rule)*.16
    s,W2=spaced(h,w,"KEEPS ARCDPS UP TO DATE",font(27*2,600),cy+size*.98,7)
    c=over(c,s*.85,(.42,.36,.31))
    yy,xx=np.mgrid[0:h,0:w]
    for sg in(-1,1):
        d=(xx-w/2)*sg-W2/2-34
        ln=ss(0,4,d)*(1-np.clip(d/230,0,1))*np.exp(-((yy-(cy+size*.98))/1.1)**2)
        c+=ln[...,None]*np.array(rule)*.7
    return c
def eye_art(W,H,cx,cy,R,seed=5,wide=1.0,nseed=900,icon=False):
    rng=np.random.default_rng(seed); yy,xx=np.mgrid[0:H,0:W].astype(np.float32)
    dx=(xx-cx)/R;dy=(yy-cy)/R
    # tilt eye slightly for menace
    a=-.10 if not icon else -.16
    ex=dx*np.cos(a)-dy*np.sin(a);ey=dx*np.sin(a)+dy*np.cos(a)
    hw=1.95*wide
    u=np.clip(ex/hw,-1,1)
    up=-.98*(1-np.abs(u)**2.0)**.85*(1+.18*u); lo=.86*(1-np.abs(u)**2.2)**.95*(1-.12*u)
    inside=np.minimum(ey-up,lo-ey); inside=np.where(np.abs(ex)<hw,inside,-np.hypot(np.abs(ex)-hw,ey))
    # scales: voronoi with size growing away from the eye
    pts=[]
    dist=lambda x,y:np.hypot(x/1.55,y)
    tries=0
    while len(pts)<nseed and tries<60000:
        tries+=1
        x=rng.uniform(-cx/R-.3,(W-cx)/R+.3);y=rng.uniform(-cy/R-.3,(H-cy)/R+.3)
        r=.10+.085*max(0,dist(x,y)-1)
        if dist(x,y)<.85: continue
        if all((x-p[0])**2+(y-p[1])**2>(r*1.25)**2 for p in pts): pts.append((x,y,r))
    P=np.array(pts,np.float32)
    wx=dx+.05*(fbm(H,W,9,3,rng)-.5);wy=dy+.05*(fbm(H,W,9,3,rng)-.5)
    f1=np.full((H,W),9.,np.float32);f2=f1.copy();idx=np.zeros((H,W),int)
    for i,(x,y,r) in enumerate(P):
        # elongated along the radial direction
        L=np.hypot(x,y);c,s=x/L,y/L
        px=wx-x;py=wy-y;rad=px*c+py*s;tan=-px*s+py*c
        d=np.sqrt((rad/1.35)**2+tan**2)/r
        n=d<f1;f2=np.where(n,f1,np.minimum(f2,d));idx=np.where(n,i,idx);f1=np.where(n,d,f1)
    edge=f2-f1; hgt=ss(0,.55,edge)*(1-.25*f1**2)
    rough=fbm(H,W,60,4,rng); hgt=hgt+.10*rough
    # orbital ridges around the lids
    ridge=np.exp(-((inside+.13)/.085)**2)*1.1+np.exp(-((inside+.36)/.10)**2)*.45
    hgt=blur(hgt*ss(0.02,.35,-inside)+ridge,1.4*R/230)
    gy,gx=np.gradient(hgt);k=R*.075;nx,ny,nz=-gx*k,-gy*k,np.ones_like(gx)
    n=np.sqrt(nx*nx+ny*ny+1);nx/=n;ny/=n;nz=nz/n
    # key: cool from above-left; warm: from the eye itself
    lx,ly,lz=-.45,-.72,.52
    key=np.clip(nx*lx+ny*ly+nz*lz,0,1); spec=np.clip(nx*-.3+ny*-.55+nz*.78,0,1)**28
    dl=np.sqrt(dx*dx+dy*dy)+1e-4; warm=np.clip(-(nx*dx+ny*dy)/dl*.95+nz*.22,0,1)
    fall=1/(1+(np.maximum(-inside,0)*3.6)**2)
    var=rng.uniform(.65,1.25,len(P))[idx]; hot=rng.uniform(0,1,len(P))[idx]
    base=np.dstack([.105*var,.050*var+.01*hot,.048*var])*(.6+.8*rough)[...,None]
    cav=(.18+.82*ss(0,.30,edge))[...,None]; cav=np.where((inside>-.24)[...,None],1,cav)
    vig=np.exp(-((dx/3.0)**2+(dy/1.75)**2))[...,None]
    c=base*cav*(key[...,None]*np.array([.62,.85,1.25])*1.15*(.12+.8*vig)+.03)
    c+=spec[...,None]*np.array([.35,.45,.6])*.30*cav*(.15+.85*vig)
    c+=(warm*fall)[...,None]*np.array([1.5,.27,.035])*.34*cav*(.35+.65*rough)[...,None]
    # molten light in seams near the eye
    seam=(1-ss(0,.16,edge))*fall**2.2*ss(.2,.5,-inside)*fbm(H,W,14,3,rng)*2
    c+=seam[...,None]*np.array([1.6,.24,.02])*.55
    # iris
    r=np.hypot(ex,ey);th=np.arctan2(ey,ex);ir=1.02
    pn=fbm(256,2048,150,4,rng,ax=.10); pn[:, -200:]=lerp(pn[:,-200:],pn[:,:200][:,::-1],np.linspace(0,1,200)[None])
    fib=samp(pn,np.clip(r/ir,0,1)*250,(th/(2*np.pi)+.5)*2040+8*np.sin(r*9))
    fib2=samp(pn,np.clip(r/ir,0,1)*90+100,((th/(2*np.pi)+.5)*2040*.5+300)%2040)
    fb=np.clip((fib-.5)*3.6+.5,0,1.6); fb2=np.clip((fib2-.5)*3+.5,0,1.5)
    slit=.215*(1-np.clip(np.abs(ey)/.90,0,1)**1.7)
    pd=np.abs(ex)-slit; ring=np.exp(-np.maximum(pd,0)*5.2)
    t=np.clip(r/ir,0,1)
    col=lerp(np.array([2.3,1.05,.16]),np.array([1.15,.20,.018]),ss(.10,.62,t)[...,None])
    col=lerp(col,np.array([.20,.012,.006]),ss(.55,1.0,t)[...,None])
    irc=col*(.10+1.05*fb*(.45+.7*fb2))[...,None]+ring[...,None]*np.array([1.5,.75,.10])*(.25+.8*fb)[...,None]
    irc*=(1-ss(.90,1.03,t))[...,None]*.97+.03
    pup=ss(-.012,.018,pd); irc=irc*pup[...,None]+np.array([.004,.002,.003])
    # lid shadow and wet highlights
    irc*=(.10+.90*ss(0,.42,ey-up))[...,None]*(.35+.65*ss(0,.16,lo-ey))[...,None]
    hl=np.exp(-(((ex+.40)/.13)**2+((ey+.40)/.085)**2)**1.6)*1.5+np.exp(-((ex-.42)**2+(ey-.40)**2)/.0035)*.5
    win=np.exp(-((ey-up-.17)/.05)**2)*ss(1.0,.2,np.abs(ex+.1))*.22
    irc+=hl[...,None]*np.array([.9,1.0,1.15])+win[...,None]*np.array([.5,.65,.9])
    im=ss(-.010,.014,inside)[...,None]; c=c*(1-im)+irc*im
    wet=np.exp(-((inside+.022)/.016)**2)*(.4+.6*ss(-.2,.8,ey)); c+=wet[...,None]*np.array([1.0,.25,.06])*.55
    lum=c*(im>.5); keep=1-im*(1-pup[...,None])*.93; c+=(blur(lum,R*.07)*.10+blur(lum,R*.40)*.13)*keep
    return c,rng
def finish(c,rng):
    o=tone(c)+rng.normal(0,.006,c.shape[:2])[...,None]
    return Image.fromarray((np.clip(o,0,1)*255).astype(np.uint8))
def splash():
    W,H=1920,960
    c,rng=eye_art(W,H,960,360,262)
    yy,xx=np.mgrid[0:H,0:W]
    c*=(1-.93*ss(560,800,yy))[...,None]
    sm=fbm(H,W,5,5,rng); c+=(ss(.45,.75,sm)*ss(420,900,yy)*np.exp(-((xx-960)/700)**2))[...,None]*np.array([.10,.028,.010])
    c+=embers(H,W,150,rng,960,620,955)
    c=title(c,H,W,742,92,(1.5,.45,.10))
    finish(c,rng).resize((960,480),Image.LANCZOS).save("assets/splash.jpg",quality=92,subsampling=0,optimize=True)
def icon():
    S=1024;c,rng=eye_art(S,S,512,520,300,seed=11,wide=.80,nseed=420,icon=True)
    yy,xx=np.mgrid[0:S,0:S]; c*=(.12+.88*np.exp(-(((xx-512)/620)**4+((yy-512)/560)**4)))[...,None]
    big=finish(c,rng);out=[]
    # smaller icons get a tighter crop so the pupil stays readable
    for s,h in((256,470),(48,400),(32,360),(24,330),(16,320)):
        im=big.crop((512-h,520-h,512+h,520+h)).resize((s,s),Image.LANCZOS)
        if s<=32: im=ImageEnhance.Contrast(im).enhance(1.2).filter(ImageFilter.UnsharpMask(.6,70,0))
        m=Image.new('L',(s*4,s*4));ImageDraw.Draw(m).rounded_rectangle([0,0,s*4-1,s*4-1],radius=int((.19 if s>32 else .15)*s*4),fill=255)
        im=im.convert('RGBA');im.putalpha(m.resize((s,s),Image.LANCZOS));out.append(im)
    out[0].save("assets/icon.ico",sizes=[i.size for i in out],append_images=out[1:])
splash();icon()
