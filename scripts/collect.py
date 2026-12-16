"""Collect public-domain design images for the word-picking cards.

Sources: Art Institute of Chicago and The Met open-access APIs (CC0 only).
Usage: python3 scripts/collect.py OUT_DIR [PER_QUERY]
Writes images plus OUT_DIR/manifest.json (one entry per image with field,
title, maker, year, license and source URL).
"""
import json, os, sys, time, urllib.parse, urllib.request

UA = {"User-Agent": "design-agent-research/0.1"}
QUERIES = [  # (field, source, query)
    ("그래픽·포스터", "aic", "poster"), ("그래픽·포스터", "met", "poster"),
    ("타이포", "aic", "alphabet lettering"), ("타이포", "met", "type specimen"),
    ("로고", "aic", "trademark"), ("로고", "met", "monogram design"),
    ("제품", "met", "chair"), ("제품", "aic", "lamp design"),
    ("패키지", "met", "label box"), ("패키지", "aic", "package design"),
    ("공간·인테리어", "aic", "thorne miniature room"), ("공간·인테리어", "met", "period room interior"),
    ("건축", "aic", "architectural drawing"), ("건축", "met", "building facade photograph"),
    ("명화", "aic", "oil painting"), ("명화", "met", "oil on canvas"), ("명화", "aic", "impressionism"),
    ("사진", "aic", "photograph"), ("사진", "met", "gelatin silver print"),
    ("패션", "met", "evening dress"), ("패션", "met", "fashion plate"), ("패션", "aic", "textile pattern"),
    ("일러스트", "aic", "illustration"), ("일러스트", "met", "woodblock print"),
    ("공예", "met", "ceramic vase"), ("공예", "aic", "glass vessel"),
]


def get(url):
    with urllib.request.urlopen(urllib.request.Request(url, headers=UA), timeout=30) as r:
        return r.read()


def aic(q, n):
    p = urllib.parse.urlencode({"q": q, "query[term][is_public_domain]": "true", "limit": n * 3,
                                "fields": "id,title,artist_title,date_display,image_id"})
    for a in json.loads(get("https://api.artic.edu/api/v1/artworks/search?" + p))["data"]:
        if a.get("image_id"):
            yield {"title": a["title"], "maker": a.get("artist_title") or "", "year": a.get("date_display") or "",
                   "license": "CC0 (Art Institute of Chicago)",
                   "source_url": f"https://www.artic.edu/artworks/{a['id']}",
                   "img": f"https://www.artic.edu/iiif/2/{a['image_id']}/full/843,/0/default.jpg"}


def met(q, n):
    p = urllib.parse.urlencode({"q": q, "hasImages": "true", "isPublicDomain": "true"})
    ids = json.loads(get("https://collectionapi.metmuseum.org/public/collection/v1.1/search?" + p)).get("objectIDs") or []
    for oid in ids[: n * 4]:
        try:
            o = json.loads(get(f"https://collectionapi.metmuseum.org/public/collection/v1/objects/{oid}"))
        except Exception:
            continue
        if o.get("isPublicDomain") and o.get("primaryImageSmall"):
            yield {"title": o.get("title", ""), "maker": o.get("artistDisplayName", ""), "year": o.get("objectDate", ""),
                   "license": "CC0 (The Met)", "source_url": o.get("objectURL", ""), "img": o["primaryImageSmall"]}


def main(out, per):
    os.makedirs(out, exist_ok=True)
    man, seen = [], set()
    for field, src, q in QUERIES:
        got = 0
        try:
            for it in (aic if src == "aic" else met)(q, per):
                if it["img"] in seen:
                    continue
                name = f"{len(man):03d}.jpg"
                try:
                    data = get(it["img"])
                except Exception as e:
                    print("skip", it["img"], e)
                    continue
                open(os.path.join(out, name), "wb").write(data)
                seen.add(it["img"])
                man.append({**it, "field": field, "source_type": "디자인 역사", "file": name})
                got += 1
                time.sleep(0.3)
                if got >= per:
                    break
        except Exception as e:
            print("query failed", field, src, q, e)
        print(field, src, q, got)
    json.dump(man, open(os.path.join(out, "manifest.json"), "w"), ensure_ascii=False, indent=1)
    print(len(man), "images")


if __name__ == "__main__":
    main(sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 2)
