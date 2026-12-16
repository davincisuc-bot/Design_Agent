"""Fetch named public-domain masterpieces from AIC and The Met.
Usage: python3 scripts/painters.py OUT_DIR  (then gemini_batch.py OUT_DIR WORDS STYLES 0 for words)"""
import json, sys, urllib.parse, urllib.request, os
UA={"User-Agent":"design-agent-research/0.1"}
def get(u): return urllib.request.urlopen(urllib.request.Request(u,headers=UA),timeout=40).read()
# (source, query, artist must contain, kr name)
T=[("aic","A Sunday on La Grande Jatte","Seurat","조르주 쇠라"),("aic","The Bedroom","Gogh","빈센트 반 고흐"),
("aic","Stacks of Wheat (End of Summer)","Monet","클로드 모네"),("aic","Paris Street; Rainy Day","Caillebotte","귀스타브 카유보트"),
("aic","Under the Wave off Kanagawa","Hokusai","가츠시카 호쿠사이"),("aic","Improvisation No. 30 (Cannons)","Kandinsky","바실리 칸딘스키"),
("aic","The Basket of Apples","Cézanne","폴 세잔"),("aic","At the Moulin Rouge","Toulouse","툴루즈-로트레크"),
("aic","The Child's Bath","Cassatt","메리 커샛"),("aic","Why Are You Angry? (No te aha oe riri)","Gauguin","폴 고갱"),
("met","Young Woman with a Water Pitcher","Vermeer","요하네스 페르메이르"),("met","Aristotle with a Bust of Homer","Rembrandt","렘브란트"),
("met","The Harvesters","Bruegel","피터르 브뤼헐"),("met","The Death of Socrates","David","자크-루이 다비드"),
("met","Wheat Field with Cypresses","Gogh","빈센트 반 고흐"),("met","View of Toledo","Greco","엘 그레코"),
("met","The Dance Class","Degas","에드가 드가"),("met","Mäda Primavesi","Klimt","구스타프 클림트"),
("met","Madame X (Madame Pierre Gautreau)","Sargent","존 싱어 사전트"),("met","Whalers","Turner","윌리엄 터너")]
out=sys.argv[1]; man=[]
for i,(src,q,art,kr) in enumerate(T):
    try:
        if src=="aic":
            u="https://api.artic.edu/api/v1/artworks/search?"+urllib.parse.urlencode({"q":q,"limit":10,"fields":"id,title,artist_title,date_display,image_id,is_public_domain"})
            hit=next(a for a in json.loads(get(u))["data"] if a.get("is_public_domain") and a.get("image_id") and art.lower() in (a.get("artist_title") or "").lower())
            img=f"https://www.artic.edu/iiif/2/{hit['image_id']}/full/843,/0/default.jpg"
            meta=dict(title=hit["title"],maker=hit["artist_title"],year=hit["date_display"],source_url=f"https://www.artic.edu/artworks/{hit['id']}",license="CC0 (Art Institute of Chicago)")
        else:
            u="https://collectionapi.metmuseum.org/public/collection/v1.1/search?"+urllib.parse.urlencode({"q":q,"hasImages":"true"})
            hit=None
            for oid in (json.loads(get(u)).get("objectIDs") or [])[:15]:
                o=json.loads(get(f"https://collectionapi.metmuseum.org/public/collection/v1/objects/{oid}"))
                if o.get("isPublicDomain") and o.get("primaryImageSmall") and art.lower() in o.get("artistDisplayName","").lower() and o.get("classification","") in ("Paintings",""):
                    hit=o;break
            if not hit: raise StopIteration
            img=hit["primaryImageSmall"]
            meta=dict(title=hit["title"],maker=hit["artistDisplayName"],year=hit["objectDate"],source_url=hit["objectURL"],license="CC0 (The Met)")
        f=f"p{i:02d}.jpg"; open(os.path.join(out,f),"wb").write(get(img))
        man.append(dict(file=f,field="명화",source_type="디자인 역사",**meta,painter_kr=kr))
        print("ok",kr,"|",meta["title"][:50],"|",meta["year"])
    except Exception as e: print("MISS",kr,q,type(e).__name__,e)
json.dump(man,open(os.path.join(out,"manifest.json"),"w"),ensure_ascii=False,indent=1)
