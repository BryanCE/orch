import re,sys,glob,os
d,pkg,imp=sys.argv[1:4]; tests=sys.argv[4:]
tset={os.path.basename(t) for t in tests}
names={}
for f in glob.glob(d+'/*.go'):
    b=os.path.basename(f)
    if b in tset or b=='export_test.go': continue
    s=open(f).read()
    if b.endswith('_test.go') and not s.startswith('package '+pkg+'\n') and 'package '+pkg+'\n' not in s[:2000]: continue
    for m in re.finditer(r'^func ([A-Za-z_]\w*)',s,re.M): names[m.group(1)]='func'
    for m in re.finditer(r'^type ([A-Za-z_]\w*)',s,re.M): names[m.group(1)]='type'
    for m in re.finditer(r'^(const|var) ([A-Za-z_]\w*)',s,re.M): names[m.group(2)]=m.group(1)
    for blk in re.finditer(r'^(const|var) \((.*?)^\)',s,re.M|re.S):
        for m in re.finditer(r'^\t([A-Za-z_]\w*)\b(?!\s*,?\s*//)',blk.group(2),re.M):
            names[m.group(1)]=blk.group(1)
        for m in re.finditer(r'^\t([A-Za-z_]\w*(?:, [A-Za-z_]\w*)+)',blk.group(2),re.M):
            for n in m.group(1).split(', '): names[n]=blk.group(1)
names.pop('_',None)
bridge={}
tok=re.compile(r'`[^`]*`|"(?:\\.|[^"\\\n])*"|\'(?:\\.|[^\'\\\n])*\'|//[^\n]*|/\*.*?\*/|[A-Za-z_]\w*',re.S)
def exp(s): return s[0].upper()+s[1:]
for t in tests:
    s=open(t).read()
    # collect names declared locally in test files at top level to ignore
    n=[0]
    def rep(m):
        w=m.group(0)
        if w[0] in '`"\'/' : return w
        if w not in names: return w
        st=m.start()
        # preceded by dot
        j=st-1
        while j>=0 and s[j] in ' \t': j-=1
        if j>=0 and s[j]=='.': return w
        k=m.end()
        # struct key like `Name:` (not :=) for type/func names
        rest=s[k:k+3]
        if re.match(r'\s*:(?!=)',s[k:k+4]) and names[w] in('type','func'): return w
        # declaration of local var: "w :=" or "var w" -> skip if shadow
        if re.match(r'\s*(:=|,\s*\w+\s*:=)',s[k:k+30]) : return w
        if re.search(r'\b(func|type|var|const)\s+$',s[max(0,st-8):st]) and True: 
            return w
        q=w
        if not w[0].isupper():
            bridge[w]=names[w]; q=exp(w)
        n[0]+=1
        return pkg+'.'+q
    s2=tok.sub(rep,s)
    s2=s2.replace('package '+pkg+'\n','package '+pkg+'_test\n',1)
    if n[0]:
        if '\nimport (' in s2: s2=s2.replace('\nimport (','\nimport (\n\t"%s"'%imp,1)
        elif re.search(r'\nimport "',s2): s2=re.sub(r'\nimport ("[^\n]*")',r'\nimport (\n\t"%s"\n\t\1\n)'%imp,s2,1)
        else: s2=s2.replace('package '+pkg+'_test\n','package '+pkg+'_test\n\nimport "%s"\n'%imp,1)
    open(t,'w').write(s2)
if bridge:
    ef=d+'/export_test.go'
    cur=open(ef).read() if os.path.exists(ef) else 'package '+pkg+'\n\n'
    for k in sorted(bridge):
        kind=bridge[k]
        line=('type %s = %s\n' if kind=='type' else ('const %s = %s\n' if kind=='const' else 'var %s = %s\n'))%(exp(k),k)
        if line not in cur: cur+=line
    open(ef,'w').write(cur)
