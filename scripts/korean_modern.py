"""Fetch public-domain Korean classical paintings and early-modern Western paintings (AIC, The Met).
Usage: python3 scripts/korean_modern.py OUT_DIR  (then gemini_batch.py OUT_DIR WORDS STYLES 0)"""
import json, sys, os, time, urllib.parse, urllib.request
UA={"User-Agent":"design-agent-research/0.1"}
def raw(u): time.sleep(0.3); return urllib.request.urlopen(urllib.request.Request(u,headers=UA),timeout=60).read()
def get(u): return json.loads(raw(u))
out=sys.argv[1]; man=[]
KR_AIC=[(185001,"작자 미상","잉어 한 쌍"),(187050,"김응원","난초"),(36610,"작자 미상","곽분양행락도")]
KR_MET=[(929078,"정선","인왕산"),(929265,"장승업","새·짐승·정물"),(646996,"장승업","청동기와 꽃 정물(기명절지)"),(860960,"정홍래","욱일호취도(해 뜨는 매)"),
(748432,"신학권","내금강 전도"),(827268,"작자 미상","칠보산도"),(73134,"작자 미상","책거리"),(853891,"작자 미상","산신과 호랑이(민화)"),
(853890,"작자 미상","수렵도 병풍"),(36029,"작자 미상(고려)","수월관음도"),(39888,"작자 미상","평사낙안(모래톱에 내리는 기러기)"),
(44760,"작자 미상","화조도"),(40429,"사모제","호숫가 정자"),(78286,"작자 미상","송록도(소나무 사이 사슴)")]
for i,(oid,kr,t) in enumerate(KR_AIC):
    a=get(f"https://api.artic.edu/api/v1/artworks/{oid}?fields=id,title,artist_display,date_display,image_id")["data"]
    f=f"k{i:02d}.jpg"; open(os.path.join(out,f),"wb").write(raw(f"https://www.artic.edu/iiif/2/{a['image_id']}/full/843,/0/default.jpg"))
    man.append(dict(file=f,field="명화",source_type="디자인 역사",title=f"{t} ({a['title'][:50]})",maker=kr,year=a["date_display"][:30],source_url=f"https://www.artic.edu/artworks/{oid}",license="CC0 (Art Institute of Chicago)",group="한국 고전")); print("ok",kr,t)
for j,(oid,kr,t) in enumerate(KR_MET):
    o=get(f"https://collectionapi.metmuseum.org/public/collection/v1/objects/{oid}")
    f=f"k{j+3:02d}.jpg"; open(os.path.join(out,f),"wb").write(raw(o["primaryImageSmall"]))
    man.append(dict(file=f,field="명화",source_type="디자인 역사",title=f"{t} ({o['title'][:50]})",maker=kr,year=o["objectDate"][:30],source_url=o["objectURL"],license="CC0 (The Met)",group="한국 고전")); print("ok",kr,t)
# modern western by artist, first public-domain painting
MOD=[("Edvard Munch","에드바르 뭉크"),("Egon Schiele","에곤 실레"),("Juan Gris","후안 그리스"),("Franz Marc","프란츠 마르크"),
("Robert Delaunay","로베르 들로네"),("Umberto Boccioni","움베르토 보초니"),("Marsden Hartley","마스든 하틀리"),("Amedeo Modigliani","아메데오 모딜리아니"),
("Kazimir Malevich","카지미르 말레비치"),("Paul Klee","파울 클레"),("Henri Rousseau","앙리 루소"),("Odilon Redon","오딜롱 르동")]
k=len(man)
for en,kr in MOD:
    hit=None
    try:
        for a in get("https://api.artic.edu/api/v1/artworks/search?"+urllib.parse.urlencode({"q":en,"limit":30,"fields":"id,title,artist_title,date_display,image_id,is_public_domain,artwork_type_title"}))["data"]:
            if a.get("is_public_domain") and a.get("image_id") and en.split()[-1].lower() in (a.get("artist_title") or "").lower() and a.get("artwork_type_title")=="Painting":
                hit=("aic",a);break
        if not hit:
            for oid in (get("https://collectionapi.metmuseum.org/public/collection/v1.1/search?"+urllib.parse.urlencode({"q":en,"hasImages":"true"})).get("objectIDs") or [])[:25]:
                o=get(f"https://collectionapi.metmuseum.org/public/collection/v1/objects/{oid}")
                if o.get("isPublicDomain") and o.get("primaryImageSmall") and en.split()[-1].lower() in o.get("artistDisplayName","").lower() and o.get("classification")=="Paintings":
                    hit=("met",o);break
        if not hit: print("MISS",kr);continue
        f=f"m{k:02d}.jpg"; k+=1
        if hit[0]=="aic":
            a=hit[1]; open(os.path.join(out,f),"wb").write(raw(f"https://www.artic.edu/iiif/2/{a['image_id']}/full/843,/0/default.jpg"))
            man.append(dict(file=f,field="명화",source_type="디자인 역사",title=a["title"][:70],maker=kr,year=a["date_display"][:30],source_url=f"https://www.artic.edu/artworks/{a['id']}",license="CC0 (Art Institute of Chicago)",group="서양 근현대"))
        else:
            o=hit[1]; open(os.path.join(out,f),"wb").write(raw(o["primaryImageSmall"]))
            man.append(dict(file=f,field="명화",source_type="디자인 역사",title=o["title"][:70],maker=kr,year=o["objectDate"][:30],source_url=o["objectURL"],license="CC0 (The Met)",group="서양 근현대"))
        print("ok",kr,man[-1]["title"],man[-1]["year"])
    except Exception as e: print("ERR",kr,e)
json.dump(man,open(os.path.join(out,"manifest.json"),"w"),ensure_ascii=False,indent=1)
